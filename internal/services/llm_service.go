package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"sync"
	"log"

	"ai-cv-evaluator/internal/config"
)

type LLMService struct {
	apiKey     string
	baseURL    string
	nerModel   string
	sumModel   string
	embModel   string
	httpClient *http.Client
}

func NewLLMService(cfg *config.Config) *LLMService {
	return &LLMService{
		apiKey:     cfg.HFAPIKey,
		baseURL:    cfg.HFBaseURL,
		nerModel:   cfg.HFNERModel,
		sumModel:   cfg.HFSumModel,
		embModel:   cfg.HFEmbModel,
		httpClient: &http.Client{},
	}
}

func (s *LLMService) callHF(model string, payload map[string]interface{}, attempts int) ([]byte, error) {
	url := fmt.Sprintf("%s/%s", s.baseURL, model)
	jsonPayload, _ := json.Marshal(payload)

	for attempt := 0; attempt < attempts; attempt++ {
		req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
		req.Header.Set("Content-Type", "application/json")

		log.Printf("[HF] Request to: %s", url)
		log.Printf("[HF] Payload: %s", string(jsonPayload))

		res, err := s.httpClient.Do(req)
		if err != nil {
			log.Printf("[HF] Request error: %v (attempt %d)", err, attempt+1)
			time.Sleep(time.Second * time.Duration(attempt+1))
			continue
		}
		defer res.Body.Close()

		body, _ := io.ReadAll(res.Body)
		log.Printf("[HF] Raw response (%d): %s", res.StatusCode, string(body))

		if res.StatusCode != http.StatusOK {
			errMsg := fmt.Sprintf("[HF] %s failed (%d): %s", model, res.StatusCode, string(body))
			log.Println(errMsg)
			time.Sleep(time.Second * time.Duration(attempt+1))
			continue
		}

		return body, nil
	}
	return nil, fmt.Errorf("failed after %d attempts to call HF model %s", attempts, model)
}

func (s *LLMService) GenerateText(prompt string) (string, error) {
	payload := map[string]interface{}{
		"inputs": prompt,
		"parameters": map[string]interface{}{
			"temperature":   0.2,
			"max_new_tokens": 200,
		},
	}

	body, err := s.callHF(s.sumModel, payload, 3)
	if err != nil {
		return "", err
	}

	var output []map[string]interface{}
	if err := json.Unmarshal(body, &output); err != nil {
		return "", fmt.Errorf("unmarshal failed: %v | body=%s", err, string(body))
	}

	if len(output) > 0 {
		if text, ok := output[0]["summary_text"].(string); ok {
			return text, nil
		}
		if text, ok := output[0]["generated_text"].(string); ok {
			return text, nil
		}
	}
	return "", fmt.Errorf("no text field found in response: %s", string(body))
}

func (s *LLMService) GenerateNER(text string) ([]NERResult, error) {
	return s.GenerateNERParallel([]string{text})
}

func (s *LLMService) GenerateNERParallel(texts []string) ([]NERResult, error) {
	var wg sync.WaitGroup
	nerResults := make([]NERResult, 0)
	mutex := &sync.Mutex{}

	for _, text := range texts {
		wg.Add(1)
		go func(t string) {
			defer wg.Done()
			payload := map[string]interface{}{"inputs": t}
			body, err := s.callHF(s.nerModel, payload, 3)
			if err != nil {
				return
			}
			var output []NERResult
			if err := json.Unmarshal(body, &output); err == nil {
				mutex.Lock()
				nerResults = append(nerResults, output...)
				mutex.Unlock()
			}
		}(text)
	}
	wg.Wait()
	return nerResults, nil
}

func (s *LLMService) GenerateSummary(text string, minLen, maxLen int) (string, error) {
	payload := map[string]interface{}{
		"inputs": text,
		"parameters": map[string]interface{}{
			"min_length": minLen,
			"max_length": maxLen,
			"no_repeat_ngram_size": 3,
		},
	}
	body, err := s.callHF(s.sumModel, payload, 3)
	if err != nil {
		return "", err
	}

	var output []map[string]string
	if err := json.Unmarshal(body, &output); err != nil {
		return "", err
	}

	if len(output) > 0 {
		return output[0]["summary_text"], nil
	}
	return "", fmt.Errorf("no summary_text in response")
}

func (s *LLMService) GetEmbedding(text string) ([]float32, error) {
	payload := map[string]interface{}{
		"inputs": text,
	}

	body, err := s.callHF(s.embModel, payload, 3)
	if err != nil {
		return nil, err
	}

	log.Printf("[HF] Parsing embedding response...")

	// Case 1: direct array [[...]]
	var arr2D [][]float32
	if err := json.Unmarshal(body, &arr2D); err == nil && len(arr2D) > 0 {
		log.Printf("[HF] Parsed embedding (2D array) length=%d", len(arr2D[0]))
		return arr2D[0], nil
	}

	// Case 2: object with 'embedding' key
	var obj map[string]interface{}
	if err := json.Unmarshal(body, &obj); err == nil {
		if emb, ok := obj["embedding"]; ok {
			floatEmb := parseFloat32Array(emb)
			if len(floatEmb) > 0 {
				log.Printf("[HF] Parsed embedding (object format) length=%d", len(floatEmb))
				return floatEmb, nil
			}
		}
	}

	// Case 3: data array under 'data' or 'vectors'
	for _, key := range []string{"data", "vectors"} {
		if data, ok := obj[key]; ok {
			floatEmb := parseFloat32Array(data)
			if len(floatEmb) > 0 {
				log.Printf("[HF] Parsed embedding (%s format) length=%d", key, len(floatEmb))
				return floatEmb, nil
			}
		}
	}

	return nil, fmt.Errorf("unable to parse embedding response: %s", string(body))
}

func parseFloat32Array(val interface{}) []float32 {
	var result []float32

	switch v := val.(type) {
	case []interface{}:
		for _, num := range v {
			switch n := num.(type) {
			case float64:
				result = append(result, float32(n))
			case int:
				result = append(result, float32(n))
			case []interface{}:
				// handle nested arrays
				result = append(result, parseFloat32Array(n)...)
			}
		}
	}
	return result
}