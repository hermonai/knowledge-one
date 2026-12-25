package embedding

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/hermon/knowledge-one/internal/logger"
	"github.com/hermon/knowledge-one/internal/models/api"
	"github.com/hermon/knowledge-one/internal/models/utils/ollama"
	ollamaapi "github.com/ollama/ollama/api"
)

// OllamaEmbedder implements text vectorization functionality using Ollama
type OllamaEmbedder struct {
	modelName                 string
	truncatePromptTokens      int
	ollamaService             *ollama.OllamaService
	dimensions                int
	modelID                   string
	supportsDimensionOverride bool
	keepAlive                 *ollamaapi.Duration
	EmbedderPooler
}

// parseOllamaEmbeddingKeepAlive leaves the server policy untouched when unset.
// A finite duration is preferred; -1 and 0 retain Ollama's explicit pin/unload
// semantics. Do not silently turn a malformed negative duration into a pin.
func parseOllamaEmbeddingKeepAlive(value string) (*ollamaapi.Duration, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	if value == "-1" {
		return &ollamaapi.Duration{Duration: -1}, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration < 0 {
		return nil, fmt.Errorf("invalid Ollama embedding keep_alive: use a non-negative duration (e.g. 30m), 0, or -1")
	}
	return &ollamaapi.Duration{Duration: duration}, nil
}

// OllamaEmbedRequest represents an Ollama embedding request
type OllamaEmbedRequest struct {
	Model                string `json:"model"`
	Prompt               string `json:"prompt"`
	TruncatePromptTokens int    `json:"truncate_prompt_tokens"`
}

// OllamaEmbedResponse represents an Ollama embedding response
type OllamaEmbedResponse struct {
	Embedding []float32 `json:"embedding"`
}

// NewOllamaEmbedder creates a new Ollama embedder
func NewOllamaEmbedder(baseURL,
	modelName string,
	truncatePromptTokens int,
	dimensions int,
	modelID string,
	pooler EmbedderPooler,
	ollamaService *ollama.OllamaService,
) (*OllamaEmbedder, error) {
	if modelName == "" {
		modelName = "nomic-embed-text"
	}

	return &OllamaEmbedder{
		modelName:            modelName,
		truncatePromptTokens: truncatePromptTokens,
		ollamaService:        ollamaService,
		EmbedderPooler:       pooler,
		dimensions:           dimensions,
		modelID:              modelID,
	}, nil
}

// ensureModelAvailable ensures that the model is available
func (e *OllamaEmbedder) ensureModelAvailable(ctx context.Context) error {
	logger.GetLogger(ctx).Infof("Ensuring model %s is available", e.modelName)
	return e.ollamaService.EnsureModelAvailable(ctx, e.modelName)
}

func (e *OllamaEmbedder) SetSupportsDimensionOverride(supported bool) {
	e.supportsDimensionOverride = supported
}

// Embed converts text to vector
func (e *OllamaEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	embedding, err := e.BatchEmbed(ctx, []string{text})
	if err != nil {
		return nil, fmt.Errorf("failed to embed text: %w", err)
	}

	return embedding[0], nil
}

// BatchEmbed converts multiple texts to vectors in batch
func (e *OllamaEmbedder) BatchEmbed(ctx context.Context, texts []string) ([][]float32, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(texts) == 0 {
		return [][]float32{}, nil
	}
	if !e.ollamaService.NativeOnly() {
		if err := e.ensureModelAvailable(ctx); err != nil {
			return nil, err
		}
	}

	// Collapse exact repeats within this request only. No text or vectors
	// survive in a shared cache across callers or knowledge bases.
	inputs := texts
	var index map[string]int
	if e.ollamaService.NativeOnly() && len(texts) > 1 {
		inputs = make([]string, 0, len(texts))
		index = make(map[string]int, len(texts))
		for _, text := range texts {
			if _, seen := index[text]; !seen {
				index[text] = len(inputs)
				inputs = append(inputs, text)
			}
		}
	}

	req := &ollamaapi.EmbedRequest{
		Model:     e.modelName,
		Input:     inputs,
		KeepAlive: e.keepAlive,
		Options:   make(map[string]interface{}),
	}
	if e.supportsDimensionOverride && e.dimensions > 0 {
		req.Dimensions = e.dimensions
	}

	// Set truncation parameters.
	//
	// truncate_prompt_tokens > 0 caps the input at that many tokens (num_ctx).
	// truncate_prompt_tokens == 0 means "no explicit cap", the same meaning the
	// OpenAI-compatible client gives it: Ollama truncates at the model's own
	// context instead of failing on long input. Previously 0 was silently turned
	// into 511, so long-context embedders such as bge-m3 (8192) only ever saw the
	// first 511 tokens of each chunk. Chunks that share their first 511 tokens
	// (table rows under the same header, repeated templates) then received
	// identical vectors, which hurts exact search and HNSW recall alike.
	truncate := true
	req.Truncate = &truncate
	if e.truncatePromptTokens > 0 {
		req.Options["num_ctx"] = e.truncatePromptTokens
	}

	// Send request
	startTime := time.Now()
	resp, err := api.RunBatch(ctx, "", inputs, 0, func(sub context.Context) (*ollamaapi.EmbedResponse, error) {
		answer, err := e.ollamaService.Embeddings(sub, req)
		if answer != nil {
			api.EmbeddingUsage{Prompt: answer.PromptEvalCount}.Record(sub)
		}
		if err == nil {
			err = validateLocalBatch(answer, len(inputs), e.dimensions)
			if err == nil && e.ollamaService.NativeOnly() {
				if answer.Model != e.modelName {
					return nil, fmt.Errorf("native embedding response has an unexpected model")
				}
				for i, row := range answer.Embeddings {
					if !slices.ContainsFunc(row, func(v float32) bool { return v != 0 }) {
						return nil, fmt.Errorf("native embedding %d has zero norm", i)
					}
				}
			}
		}
		return answer, err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get embedding vectors: %w", err)
	}

	if resp == nil {
		return nil, fmt.Errorf("embedding batch did not run")
	}
	logger.GetLogger(ctx).Debugf("Embedding vector retrieval took: %v", time.Since(startTime))
	if len(inputs) == len(texts) {
		return resp.Embeddings, nil
	}
	rows := make([][]float32, len(texts))
	for i, text := range texts {
		// Index writers may mutate vectors in place. Repeated chunks need
		// their own backing storage even when their embeddings are identical.
		rows[i] = slices.Clone(resp.Embeddings[index[text]])
	}
	return rows, nil
}

// Each position is bound to a source chunk. Reject the whole result before a
// missing row or a changed model width can misalign the vector index.
func validateLocalBatch(resp *ollamaapi.EmbedResponse, count, width int) error {
	if resp == nil || len(resp.Embeddings) != count {
		return fmt.Errorf("expected one vector per input (%d)", count)
	}
	for i, row := range resp.Embeddings {
		if width <= 0 {
			width = len(row)
		}
		if len(row) == 0 || len(row) != width {
			return fmt.Errorf("embedding %d has width %d, expected %d nonempty values", i, len(row), width)
		}
		for _, value := range row {
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
				return fmt.Errorf("embedding %d contains a non-finite value", i)
			}
		}
	}
	return nil
}

// GetModelName returns the model name
func (e *OllamaEmbedder) GetModelName() string {
	return e.modelName
}

// GetDimensions returns the vector dimensions
func (e *OllamaEmbedder) GetDimensions() int {
	return e.dimensions
}

// GetModelID returns the model ID
func (e *OllamaEmbedder) GetModelID() string {
	return e.modelID
}
