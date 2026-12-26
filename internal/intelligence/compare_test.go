package intelligence

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComparisonCorpus(t *testing.T) {
	data, err := os.ReadFile("testdata/comparisons.json")
	require.NoError(t, err)
	var cases []struct {
		Name, Field, Status  string
		Text, Values, Quotes []string
	}
	require.NoError(t, json.Unmarshal(data, &cases))
	require.GreaterOrEqual(t, len(cases), 12)
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			var rows []chunk
			source := map[string]string{}
			for i, body := range tc.Text {
				id := fmt.Sprint(i)
				rows = append(rows, chunk{ID: id, KnowledgeID: "doc" + id, Content: body})
				source[id] = body
			}
			report, err := compare("kb", CompareRequest{Fields: []string{tc.Field}}, rows)
			require.NoError(t, err)
			require.Equal(t, "extracted_unverified", report.Trust)
			finding := report.Findings[0]
			require.Equal(t, tc.Status, finding.Status)
			var values, quotes []string
			for _, v := range finding.Observations {
				values = append(values, v.Value)
				docs := map[string]bool{}
				for _, c := range v.Citations {
					quotes = append(quotes, c.Quote)
					require.Contains(t, source, c.ChunkID)
					require.Equal(t, c.Quote, source[c.ChunkID][c.Start:c.End])
					docs[c.ChunkID] = true
				}
				require.Equal(t, len(docs), v.DocumentCount)
			}
			require.ElementsMatch(t, tc.Values, values)
			require.ElementsMatch(t, tc.Quotes, quotes)
		})
	}
}

func TestSelectionBounds(t *testing.T) {
	for _, r := range []CompareRequest{
		{},
		{KnowledgeIDs: []string{"a"}, ChunkIDs: []string{"b"}, Fields: []string{"X"}},
		{KnowledgeIDs: []string{"a", "a"}, Fields: []string{"X"}},
		{KnowledgeIDs: make([]string, 9), Fields: []string{"X"}},
		{ChunkIDs: []string{"a"}, Fields: []string{"X", "X"}},
		{ChunkIDs: []string{"a", "a"}, Fields: []string{"X"}},
		{ChunkIDs: []string{"a"}, Fields: []string{"X:"}},
		{ChunkIDs: []string{"a"}, Fields: []string{"X"}, ExpectedSnapshot: "untrusted"},
		{ChunkIDs: make([]string, 33), Fields: []string{"X"}},
		{ChunkIDs: []string{"a"}, Fields: make([]string, 9)},
	} {
		require.Error(t, r.validate())
	}
	for _, body := range []string{strings.Repeat("X: a\n", 257), strings.Repeat("字", 8193)} {
		result, err := compare("kb", CompareRequest{Fields: []string{"X"}}, []chunk{{ID: "c", Content: body}})
		require.Error(t, err)
		require.Nil(t, result)
	}
}

func BenchmarkComparison(b *testing.B) {
	for _, n := range []int{2, maxChunks, maxDocumentChunks} {
		b.Run(fmt.Sprintf("%d-chunks", n), func(b *testing.B) {
			rows := make([]chunk, n)
			for i := range rows {
				rows[i] = chunk{ID: fmt.Sprint(i), KnowledgeID: fmt.Sprint(i % maxDocuments), Content: strings.Repeat("Detail: text\n", 300) + "Limit: 40 C\nStatus: draft"}
			}
			req := CompareRequest{Fields: []string{"Limit", "Status", "Unknown"}}
			if n == maxDocumentChunks {
				for i := range maxDocuments {
					req.KnowledgeIDs = append(req.KnowledgeIDs, fmt.Sprint(i))
				}
			}
			b.ReportAllocs()
			b.SetBytes(int64(n * len(rows[0].Content)))
			for b.Loop() {
				if _, err := compare("kb", req, rows); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
