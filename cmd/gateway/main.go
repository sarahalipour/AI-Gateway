package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"mini-ai-gateway/internal/middleware"
	"mini-ai-gateway/internal/provider"
	"mini-ai-gateway/internal/usage"
)

type ChatRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type ChatResponse struct {
	Model  string `json:"model"`
	Reply  string `json:"reply"`
	Tokens int    `json:"tokens"`
}

func chatHandler(p provider.ChatProvider, tracker *usage.Tracker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()
		success := false
		var tokens int64

		defer func() {
			tracker.Record(
				r.Header.Get("X-API-Key"),
				success,
				tokens,
				time.Since(start),
			)
		}()

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req ChatRequest

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		result, err := p.Chat(ctx, req.Model, req.Prompt)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				http.Error(w, "Upstream timeout", http.StatusGatewayTimeout)
				return
			}

			http.Error(w, "Provider error", http.StatusBadGateway)
			return
		}

		success = true
		tokens = int64(result.Tokens)

		response := ChatResponse{
			Model:  result.Model,
			Reply:  result.Reply,
			Tokens: result.Tokens,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}
func usageHandler(tracker *usage.Tracker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		clientID := r.Header.Get("X-API-Key")
		stats := tracker.Get(clientID)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	}
}

func main() {
	apiKey := "my-secret-key"

	limiter := middleware.NewRateLimiter(5, 0.5)

	mockLLM := &provider.MockProvider{
		Delay: 1 * time.Second,
	}

	tracker := usage.NewTracker()

	handler := middleware.APIKeyAuth(
		middleware.RateLimitMiddleware(
			limiter,
			chatHandler(mockLLM, tracker),
		),
		apiKey,
	)

	http.Handle("/v1/chat/completions", handler)
	http.Handle(
	"/v1/usage",
	middleware.APIKeyAuth(
		http.HandlerFunc(usageHandler(tracker)),
		apiKey,
	),
)

	log.Println("Mini AI Gateway running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}