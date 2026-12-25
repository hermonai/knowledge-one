package embedding

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/hermon/knowledge-one/internal/models/utils/ollama"
	"github.com/hermon/knowledge-one/internal/types"
	"github.com/stretchr/testify/require"
)

// Opt-in: loads an existing model with synthetic text, without pulling models
// or writing memory/index data. The model may remain resident for 30 minutes.
func TestLiveOllamaEmbeddingWarmBudget(t *testing.T) {
	base := os.Getenv("KNOWLEDGE_ONE_OLLAMA_TEST_URL")
	model := os.Getenv("KNOWLEDGE_ONE_OLLAMA_TEST_MODEL")
	if base == "" || model == "" {
		t.Skip("set KNOWLEDGE_ONE_OLLAMA_TEST_URL and KNOWLEDGE_ONE_OLLAMA_TEST_MODEL for a live warm-budget check")
	}
	t.Setenv("OLLAMA_BASE_URL", base)
	svc, err := ollama.GetOllamaService()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	available, err := svc.IsModelAvailable(ctx, model)
	require.NoError(t, err)
	require.True(t, available, "test must not pull a missing model")
	e, err := NewEmbedder(Config{
		Source: types.ModelSourceLocal, ModelName: model, TruncatePromptTokens: 511,
		ExtraConfig: map[string]string{"keep_alive": "30m"},
	}, nil, svc)
	require.NoError(t, err)
	start := time.Now()
	vector, err := e.Embed(ctx, "Synthetic embedding warm-up")
	require.NoError(t, err)
	require.NotEmpty(t, vector)
	t.Logf("warm-up: %s; dimensions=%d", time.Since(start), len(vector))
	for i := 0; i < 5; i++ {
		queryCtx, queryCancel := context.WithTimeout(types.WithEmbedQuery(context.Background()), 2*time.Second)
		start := time.Now()
		got, err := e.Embed(queryCtx, "合成诊断文本：查询图纸编号。")
		elapsed := time.Since(start)
		queryCancel()
		require.NoError(t, err, "warm request %d exceeded the memory recall budget", i+1)
		require.Len(t, got, len(vector))
		t.Logf("warm request %d: %s", i+1, elapsed)
	}
}

// TestLiveNativeRowOrder exercises both real tokenization and per-request
// deduplication. Only a configured native loopback endpoint may run this test.
func TestLiveNativeRowOrder(t *testing.T) {
	base := os.Getenv("KNOWLEDGE_ONE_OLLAMA_TEST_URL")
	model := os.Getenv("KNOWLEDGE_ONE_OLLAMA_TEST_MODEL")
	if base == "" || model == "" {
		t.Skip("set KNOWLEDGE_ONE_OLLAMA_TEST_URL and KNOWLEDGE_ONE_OLLAMA_TEST_MODEL")
	}
	t.Setenv("OLLAMA_BASE_URL", base)
	svc, err := ollama.GetOllamaService()
	require.NoError(t, err)
	if !svc.NativeOnly() {
		t.Skip("requires a native Hermon server")
	}
	e, err := NewOllamaEmbedder("", model, 0, 0, "", nil, svc)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	texts := []string{"Freight due on Friday", "Lease for a warehouse", "Freight due on Friday"}
	rows, err := e.BatchEmbed(ctx, texts)
	require.NoError(t, err)
	require.Len(t, rows, len(texts))
	require.Equal(t, rows[0], rows[2])
	require.NotEqual(t, rows[0], rows[1])
	for i, text := range texts[:2] {
		single, err := e.Embed(ctx, text)
		require.NoError(t, err)
		require.Len(t, single, len(rows[i]))
		var dot float64
		for j, v := range single {
			dot += float64(v) * float64(rows[i][j])
		}
		// The native contract returns unit vectors.
		require.InDelta(t, 1, dot, 0.001)
	}
}
