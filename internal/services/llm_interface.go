package services

type LLM interface {
	GenerateText(prompt string) (string, error)
	GetEmbedding(text string) ([]float32, error)
	GenerateNER(text string) ([]NERResult, error)
	GenerateNERParallel(texts []string) ([]NERResult, error)
	GenerateSummary(text string, minLen, maxLen int) (string, error)
}

type NERResult struct {
	EntityGroup string  `json:"entity_group"`
	Word        string  `json:"word"`
	Score       float64 `json:"score"`
	Start       int     `json:"start"`
	End         int     `json:"end"`
}