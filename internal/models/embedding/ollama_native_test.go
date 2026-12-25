package embedding

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/hermon/knowledge-one/internal/models/utils/ollama"
	ollamaapi "github.com/ollama/ollama/api"
	"github.com/stretchr/testify/require"
)

func TestNativeEmbeddingCallsOnlyTheInstalledModel(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var req struct {
			Model string
			Input []string
		}
		if r.URL.Path != "/native/api/embed" || r.Method != http.MethodPost ||
			json.NewDecoder(r.Body).Decode(&req) != nil || req.Model != "local" || len(req.Input) != 2 {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"local","embeddings":[[1,0],[0,1]]}`))
	}))
	defer srv.Close()
	t.Setenv("OLLAMA_BASE_URL", srv.URL+"/native/")
	svc, err := ollama.GetOllamaService()
	require.NoError(t, err)
	e, err := NewOllamaEmbedder("", "local", 0, 2, "", nil, svc)
	require.NoError(t, err)
	ctx := context.Background()
	empty, err := e.BatchEmbed(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, empty)
	rows, err := e.BatchEmbed(ctx, []string{"one", "two", "one"})
	require.NoError(t, err)
	require.Equal(t, [][]float32{{1, 0}, {0, 1}, {1, 0}}, rows)
	rows[0][0] = 0
	require.Equal(t, float32(1), rows[2][0])
	require.Error(t, svc.PullModel(ctx, "absent"))
	require.Equal(t, int32(1), calls.Load())
}

func TestNativeEmbeddingLimits(t *testing.T) {
	t.Setenv("OLLAMA_BASE_URL", "https://example.invalid/native")
	_, err := ollama.GetOllamaService()
	require.Error(t, err)
	require.Error(t, validateLocalBatch(nil, 1, 0))
	for _, rows := range [][][]float32{
		{{1}}, {{1}, {2}, {3}}, {{}, {}}, {{1}, {2, 3}},
		{{1}, {float32(math.NaN())}}, {{float32(math.Inf(-1))}, {0}},
	} {
		require.Error(t, validateLocalBatch(&ollamaapi.EmbedResponse{Embeddings: rows}, 2, 0))
	}
	require.Error(t, validateLocalBatch(&ollamaapi.EmbedResponse{Embeddings: [][]float32{{1}}}, 1, 2))
}

func TestNativeEmbeddingRejectsMislabelledOrEmptyVectors(t *testing.T) {
	for _, body := range []string{
		`{"model":"wrong","embeddings":[[1,0]]}`,
		`{"embeddings":[[1,0]]}`,
		`{"model":"local","embeddings":[[0,0]]}`,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		}))
		t.Setenv("OLLAMA_BASE_URL", srv.URL+"/native")
		svc, err := ollama.GetOllamaService()
		require.NoError(t, err)
		e, err := NewOllamaEmbedder("", "local", 0, 2, "", nil, svc)
		require.NoError(t, err)
		rows, err := e.BatchEmbed(context.Background(), []string{"x", "x"})
		srv.Close()
		require.Error(t, err)
		require.Nil(t, rows)
	}
}
