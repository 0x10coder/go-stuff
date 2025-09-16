package app

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"context"
	"encoding/json"

	"github.com/0x1coder/go-stuff/rag-demo/storage"
	"github.com/google/uuid"
)

type UploadRequest struct {
	Documents []storage.Document `json:"documents"`
}

type UploadResponse struct {
	Message string   `json:"message"`
	IDs     []string `json:"ids,omitempty"`
}

func (a *App) uploadHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req UploadRequest
	err = json.Unmarshal(body, &req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	var storedIDs []string
	for _, doc := range req.Documents {
		doc.ID = uuid.New().String()
		vectors, _ := a.generateEmbedding(ctx, doc.Content)
		if err := a.storage.StoreDocument(ctx, doc, vectors); err != nil {
			http.Error(w, fmt.Sprintf("Failed to store document: %v", err), http.StatusInternalServerError)
			return
		}
		storedIDs = append(storedIDs, doc.ID)
	}

	body, err = json.Marshal(&UploadResponse{
		Message: "Documents uploaded successfully",
		IDs:     storedIDs,
	})
	if err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	_, _ = w.Write(body)
}
