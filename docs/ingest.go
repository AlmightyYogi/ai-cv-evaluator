package main

import (
	"fmt"
	"log"

	"ai-cv-evaluator/internal/config"
	"ai-cv-evaluator/internal/helpers"
	"ai-cv-evaluator/internal/repositories"
	"ai-cv-evaluator/internal/services"
	"github.com/joho/godotenv"
	"strings"
)

func main() {
	godotenv.Load()
	cfg := config.NewConfig()
	llmService := services.NewLLMService(cfg)
	chromaRepo := repositories.NewChromaRepo(cfg.ChromaURL)

	docs := []string{"docs/job_description.pdf", "docs/case_study_brief.pdf", "docs/scoring_rubric.pdf"}

	var texts []string
	var embeddings [][]float32
	var ids []string

	for i, path := range docs {
		text, err := helpers.ParsePDF(path)
		if err != nil {
			log.Fatal(err)
		}
		chunks := splitTextChunks(text, 500)
		for j, chunk := range chunks {
			emb, err := llmService.GetEmbedding(chunk)
			if err != nil {
				log.Fatal(err)
			}
			texts = append(texts, chunk)
			embeddings = append(embeddings, emb)
			ids = append(ids, fmt.Sprintf("doc_%d_chunk_%d", i, j))
		}
	}

	if err := chromaRepo.Ingest("evaluation_docs", texts, embeddings, ids); err != nil {
		log.Fatal(err)
	}
	log.Println("Ingested successfully")
}

func splitTextChunks(text string, chunkSize int) []string {
    var chunks []string
    text = strings.TrimSpace(text)
    for i := 0; i < len(text); i += chunkSize {
        end := i + chunkSize
        if end > len(text) {
            end = len(text)
        }
        chunk := text[i:end]
        if len(chunk) > 0 {
            chunks = append(chunks, chunk)
            log.Printf("Chunk %d length: %d", len(chunks), len(chunk))
        }
    }
    return chunks
}