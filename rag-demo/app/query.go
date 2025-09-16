package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type QueryRequest struct {
	Query string `json:"query"`
}

type QueryResponse struct {
	Answer string `json:"answer"`
}

func (a *App) queryHandler(w http.ResponseWriter, r *http.Request) {
	var req QueryRequest

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = json.Unmarshal(body, &req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	relevantDocs, err := a.retriever.Retrieve(ctx, req.Query, 10)
	if err != nil {
		http.Error(w, fmt.Sprintf("Retrieval failed: %v", err), http.StatusInternalServerError)
		return
	}

	answer, err := a.generator.GenerateAnswer(ctx, req.Query, relevantDocs)
	if err != nil {
		http.Error(w, fmt.Sprintf("Generation failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	body, err = json.Marshal(QueryResponse{
		Answer: answer,
	})
	if err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(body)

}
