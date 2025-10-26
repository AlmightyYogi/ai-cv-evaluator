# AI CV Evaluator

## Overview
This is a backend service for automating job application screening using AI. It evaluates candidate CV and project report against job description and case study brief.

## Design Choices
- Backend: Go with Gin for fast API.
- LLM: Hugging Face Inference API with NER (bert-large-cased) for extraction and BART for summarization/feedback.
- Vector DB: Chroma for RAG.
- Async: Goroutines for long-running evaluation.
- Error Handling: Retry with backoff for API calls.
- Scoring: Extract entities, match with rubric, average scores.
- Trade-offs: Free HF API has rate limits, so chunking and retry implemented.
- Edge Cases: Invalid PDF, empty chunks, API timeouts tested with simulations.

## Run Instructions
1. Install Go, PostgreSQL, Chroma (pip install chromadb, chroma run --path ./chroma_data).
2. Set .env:
   DB_URL=postgres://user:pass@localhost:5432/db
   HF_API_KEY=your_key
   HF_BASE_URL=https://api-inference.huggingface.co/models
   HF_NER_MODEL=dbmdz/bert-large-cased-finetuned-conll03-english
   HF_SUM_MODEL=facebook/bart-large-cnn
   HF_EMB_MODEL=sentence-transformers/all-MiniLM-L6-v2
   CHROMA_URL=http://localhost:8000
3. Run ingestion: go run docs/ingest.go
4. Run app: go run main.go
5. Test with Postman: Upload PDF, evaluate, get result.

## Bonus
- UI sederhana dengan Bootstrap.
- NER for structured parse.