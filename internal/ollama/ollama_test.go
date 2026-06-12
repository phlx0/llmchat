package ollama_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/phlx0/llmchat/internal/ollama"
)

func withServer(t *testing.T, handler http.HandlerFunc) func() {
	t.Helper()
	srv := httptest.NewServer(handler)
	orig := ollama.BaseURL
	ollama.BaseURL = srv.URL
	t.Cleanup(func() {
		srv.Close()
		ollama.BaseURL = orig
	})
	return srv.Close
}

func TestFetchModels(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"models": []map[string]any{
				{"name": "qwen3:8b"},
				{"name": "llama3:8b"},
			},
		})
	})

	models, err := ollama.FetchModels()
	if err != nil {
		t.Fatalf("FetchModels: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
	if models[0] != "llama3:8b" || models[1] != "qwen3:8b" {
		t.Errorf("expected sorted models, got %v", models)
	}
}

func TestFetchModels_Unreachable(t *testing.T) {
	orig := ollama.BaseURL
	ollama.BaseURL = "http://127.0.0.1:1"
	defer func() { ollama.BaseURL = orig }()

	_, err := ollama.FetchModels()
	if err == nil {
		t.Fatal("expected error for unreachable server")
	}
	if !strings.Contains(err.Error(), "ollama unreachable") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestStartStream(t *testing.T) {
	chunks := []struct {
		content  string
		thinking string
		done     bool
	}{
		{"Hello", "some thinking", false},
		{" world", "", true},
	}

	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			http.NotFound(w, r)
			return
		}
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		for _, c := range chunks {
			fmt.Fprintf(w, `{"message":{"content":%q,"thinking":%q},"done":%v}`+"\n",
				c.content, c.thinking, c.done)
			flusher.Flush()
		}
	})

	ch := make(chan ollama.Chunk, 10)
	ollama.StartStream(context.Background(), []ollama.Message{{Role: "user", Content: "hi"}}, "test-model", false, ch)

	var contents []string
	var thinking string
	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatalf("unexpected error: %v", chunk.Err)
		}
		contents = append(contents, chunk.Content)
		thinking += chunk.Thinking
		if chunk.Done {
			break
		}
	}

	got := strings.Join(contents, "")
	if got != "Hello world" {
		t.Errorf("expected %q, got %q", "Hello world", got)
	}
	if thinking != "some thinking" {
		t.Errorf("expected thinking %q, got %q", "some thinking", thinking)
	}
}

func TestStartStream_Cancel(t *testing.T) {
	unblock := make(chan struct{})
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, `{"message":{"content":"x"},"done":false}`)
		flusher.Flush()
		select {
		case <-unblock:
		case <-r.Context().Done():
		}
	})
	t.Cleanup(func() { close(unblock) })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := make(chan ollama.Chunk, 10)
	ollama.StartStream(ctx, []ollama.Message{{Role: "user", Content: "hi"}}, "model", false, ch)

	first := <-ch
	if first.Err != nil || first.Done {
		t.Fatalf("unexpected first chunk: %+v", first)
	}

	cancel()

	deadline := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("channel not closed within 5s after cancel")
		}
	}
}
