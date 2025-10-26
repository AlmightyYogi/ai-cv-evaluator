package services

import (
	"ai-cv-evaluator/internal/repositories"
	"fmt"
	"strings"
)

type RAGService struct {
	repo       *repositories.ChromaRepo
	llmService LLM
}

func NewRAGService(repo *repositories.ChromaRepo, llm LLM) *RAGService {
	return &RAGService{repo: repo, llmService: llm}
}

func (s *RAGService) Retrieve(collection string, query string) (string, error) {
	emb, err := s.llmService.GetEmbedding(query)
	if err != nil {
		return "", err
	}
	docs, err := s.repo.Query(collection, emb, 5)
	if err != nil {
		return "", fmt.Errorf("failed to query chroma: %w", err)
	}

	out := strings.Join(docs, "\n")

	if len(out) > 3000 {
		summary, err := s.llmService.GenerateSummary(out, 500, 1000)
		if err == nil {
			out = summary
		}
	}

	return out, nil
}