package repositories

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type ChromaRepo struct {
	baseURL string
	client  *http.Client
	ctx     context.Context
}

func NewChromaRepo(baseURL string) *ChromaRepo {
	return &ChromaRepo{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{},
		ctx:     context.Background(),
	}
}

func (r *ChromaRepo) EnsureCollection(collection string) error {
	url := fmt.Sprintf("%s/api/v2/collections", r.baseURL)
	payload := map[string]any{"name": collection}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to call create collection: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 && resp.StatusCode != 409 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("create collection failed: %s", string(b))
	}
	return nil
}

func (r *ChromaRepo) Ingest(collection string, texts []string, embeddings [][]float32, ids []string) error {
	if err := r.EnsureCollection(collection); err != nil {
		return err
	}

	addUrl := fmt.Sprintf("%s/api/v2/collections/%s/add", r.baseURL, collection)
	payload := map[string]any{
		"ids":			ids,
		"documents":	texts,
		"embeddings":	embeddings,
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", addUrl, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to add documents: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("add documents failed: %d %s", resp.StatusCode, string(b))
	}
	return nil
}

func (r *ChromaRepo) Query(collection string, queryEmbedding []float32, nResults int) ([]string, error) {
	url := fmt.Sprintf("%s/api/v2/collections/documents/query", r.baseURL)

	payload := map[string]any{
		"query_embeddings": [][]float32{queryEmbedding},
		"n_results":        nResults,
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("query failed: %d %s", resp.StatusCode, string(b))
	}

	var result struct {
		Documents [][]string `json:"documents"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}
	if len(result.Documents) == 0 {
		return nil, nil
	}

	return result.Documents[0], nil
}
