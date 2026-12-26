// Package intelligence compares explicit observations in authorized source text.
// It never promotes a match or a document count to a verified fact.
package intelligence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	apierr "github.com/hermon/knowledge-one/internal/errors"
)

const (
	method            = "explicit-field/v1"
	maxChunks         = 32
	maxDocuments      = 8
	maxDocumentChunks = 128
	maxFields         = 8
	maxRunes          = 8192
	maxMatches        = 256
)

type CompareRequest struct {
	// Select either chunks or documents in the current knowledge base.
	ChunkIDs []string `json:"chunk_ids,omitempty" minItems:"1" maxItems:"32"`
	// Includes all enabled text chunks of the documents, up to 128 in total.
	KnowledgeIDs     []string `json:"knowledge_ids,omitempty" minItems:"1" maxItems:"8"`
	Fields           []string `json:"fields" binding:"required" minItems:"1" maxItems:"8"`
	ExpectedSnapshot string   `json:"expected_snapshot,omitempty"`
}

type Source struct {
	ChunkID     string `json:"chunk_id"`
	KnowledgeID string `json:"knowledge_id"`
	Revision    int    `json:"content_revision"`
	SHA256      string `json:"sha256"`
}

// Citation offsets refer to the current chunk body, in UTF-8 bytes, end exclusive.
type Citation struct {
	ChunkID string `json:"chunk_id"`
	Start   int    `json:"start_byte"`
	End     int    `json:"end_byte"`
	Quote   string `json:"quote"`
}

type Observation struct {
	Value         string     `json:"value"`
	DocumentCount int        `json:"document_count"`
	Citations     []Citation `json:"citations"`
}

type Finding struct {
	Field             string        `json:"field"`
	Status            string        `json:"status" enums:"missing,observed,potential_conflict"`
	Observations      []Observation `json:"observations"`
	UnmatchedChunkIDs []string      `json:"unmatched_chunk_ids"`
}

type Report struct {
	KnowledgeBaseID string    `json:"knowledge_base_id"`
	Method          string    `json:"method"`
	Trust           string    `json:"trust"`
	Snapshot        string    `json:"snapshot"`
	Sources         []Source  `json:"sources"`
	Findings        []Finding `json:"findings"`
}

func (r CompareRequest) validate() error {
	if (r.ChunkIDs != nil) == (r.KnowledgeIDs != nil) {
		return apierr.NewBadRequestError("Specify either chunk_ids or knowledge_ids")
	}
	ids, limit := r.ChunkIDs, maxChunks
	if r.KnowledgeIDs != nil {
		ids, limit = r.KnowledgeIDs, maxDocuments
	}
	if len(ids) == 0 || len(ids) > limit || len(r.Fields) == 0 || len(r.Fields) > maxFields {
		return apierr.NewBadRequestError("Select 1–32 chunks or 1–8 documents, and 1–8 fields")
	}
	for i, id := range ids {
		if id == "" || len(id) > 128 || strings.TrimSpace(id) != id || strings.IndexFunc(id, unicode.IsControl) >= 0 || slices.Contains(ids[:i], id) {
			return apierr.NewBadRequestError("Invalid or duplicate source ID")
		}
	}
	for i, label := range r.Fields {
		if label == "" || len(label) > 256 || strings.TrimSpace(label) != label || strings.ContainsAny(label, ":：") ||
			strings.IndexFunc(label, unicode.IsControl) >= 0 || slices.Contains(r.Fields[:i], label) {
			return apierr.NewBadRequestError("Invalid or duplicate field")
		}
	}
	if r.ExpectedSnapshot != "" {
		if b, err := hex.DecodeString(r.ExpectedSnapshot); err != nil || len(b) != sha256.Size {
			return apierr.NewBadRequestError("Invalid snapshot")
		}
	}
	return nil
}

type chunk struct {
	ID              string
	KnowledgeID     string
	ContentRevision int
	IndexStatus     string
	Content         string
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// compare takes complete source rows sorted by ID. The snapshot also binds
// unmatched rows, so adding a value to a previously silent source invalidates it.
func compare(kbID string, req CompareRequest, rows []chunk) (*Report, error) {
	out := &Report{KnowledgeBaseID: kbID, Method: method, Trust: "extracted_unverified"}
	for _, r := range rows {
		if !utf8.ValidString(r.Content) || utf8.RuneCountInString(r.Content) > maxRunes {
			return nil, apierr.NewConflictError("Evidence requires complete UTF-8 chunks of at most 8192 characters")
		}
		out.Sources = append(out.Sources, Source{r.ID, r.KnowledgeID, r.ContentRevision, digest([]byte(r.Content))})
	}
	// Preserve v1 chunk snapshots. Document selections also bind the mode,
	// since a chunk replay would miss newly added chunks in those documents.
	parts := []any{method, kbID, req.Fields, out.Sources}
	if req.KnowledgeIDs != nil {
		parts = append(parts, "documents")
	}
	manifest, err := json.Marshal(parts)
	if err != nil {
		return nil, err
	}
	out.Snapshot = digest(manifest)
	if req.ExpectedSnapshot != "" && req.ExpectedSnapshot != out.Snapshot {
		return nil, apierr.NewConflictError("Evidence changed. Compare again before using this report")
	}
	lookup := make(map[string]int)
	for i, label := range req.Fields {
		lookup[label] = i
		out.Findings = append(out.Findings, Finding{Field: label, Status: "missing", Observations: []Observation{}, UnmatchedChunkIDs: []string{}})
	}
	type group struct {
		field int
		value string
	}
	indexes := map[group]int{}
	documents := map[group]map[string]bool{}
	count := 0
	for _, r := range rows {
		var matched [maxFields]bool
		offset := 0
		for line := range strings.SplitSeq(r.Content, "\n") {
			start := offset
			offset += len(line) + 1
			line = strings.TrimSuffix(line, "\r")
			pos := strings.IndexAny(line, ":：")
			if pos < 0 {
				continue
			}
			i, ok := lookup[strings.TrimSpace(line[:pos])]
			if !ok {
				continue
			}
			_, width := utf8.DecodeRuneInString(line[pos:])
			value := strings.TrimSpace(line[pos+width:])
			if value == "" {
				continue
			}
			count++
			if count > maxMatches {
				return nil, apierr.NewBadRequestError("Over 256 matches. Narrow the selection")
			}
			matched[i] = true
			f := &out.Findings[i]
			key := group{i, value}
			j, exists := indexes[key]
			if !exists {
				j = len(f.Observations)
				indexes[key] = j
				documents[key] = map[string]bool{}
				f.Observations = append(f.Observations, Observation{Value: value})
				f.Status = "observed"
				if j > 0 {
					f.Status = "potential_conflict"
				}
			}
			v := &f.Observations[j]
			documents[key][r.KnowledgeID] = true
			v.DocumentCount = len(documents[key])
			v.Citations = append(v.Citations, Citation{r.ID, start, start + len(line), line})
		}
		for i := range out.Findings {
			if !matched[i] {
				out.Findings[i].UnmatchedChunkIDs = append(out.Findings[i].UnmatchedChunkIDs, r.ID)
			}
		}
	}
	return out, nil
}
