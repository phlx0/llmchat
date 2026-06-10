package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"
)

var BaseURL = "http://localhost:11434"

var tagsClient = &http.Client{Timeout: 10 * time.Second}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Chunk struct {
	Content  string
	Thinking string
	Done     bool
	Err      error
}

type chatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
	Think    bool      `json:"think"`
}

type chatResponseMsg struct {
	Content  string `json:"content"`
	Thinking string `json:"thinking"`
}

type chatResponse struct {
	Message chatResponseMsg `json:"message"`
	Done    bool            `json:"done"`
}

type tagsResponse struct {
	Models []struct {
		Name string `json:"name"`
	} `json:"models"`
}

func FetchModels() ([]string, error) {
	resp, err := tagsClient.Get(BaseURL + "/api/tags")
	if err != nil {
		return nil, fmt.Errorf("ollama unreachable: %w", err)
	}
	defer resp.Body.Close()
	var result tagsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	names := make([]string, len(result.Models))
	for i, m := range result.Models {
		names[i] = m.Name
	}
	sort.Strings(names)
	return names, nil
}

func StartStream(ctx context.Context, messages []Message, model string, think bool, ch chan<- Chunk) {
	go func() {
		defer close(ch)

		body, err := json.Marshal(chatRequest{
			Model:    model,
			Messages: messages,
			Stream:   true,
			Think:    think,
		})
		if err != nil {
			ch <- Chunk{Err: err, Done: true}
			return
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, BaseURL+"/api/chat", bytes.NewReader(body))
		if err != nil {
			ch <- Chunk{Err: err, Done: true}
			return
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				ch <- Chunk{Done: true}
			} else {
				ch <- Chunk{Err: fmt.Errorf("ollama unreachable: %w", err), Done: true}
			}
			return
		}
		defer resp.Body.Close()
		stop := context.AfterFunc(ctx, func() { resp.Body.Close() })
		defer stop()

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		for scanner.Scan() {
			line := scanner.Bytes()
			if len(line) == 0 {
				continue
			}
			var chunk chatResponse
			if err := json.Unmarshal(line, &chunk); err != nil {
				continue
			}
			ch <- Chunk{
				Content:  chunk.Message.Content,
				Thinking: chunk.Message.Thinking,
				Done:     chunk.Done,
			}
			if chunk.Done {
				return
			}
		}
		if err := scanner.Err(); err != nil && ctx.Err() == nil {
			ch <- Chunk{Err: err, Done: true}
		}
	}()
}
