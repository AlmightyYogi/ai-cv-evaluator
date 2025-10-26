package config

import "os"

type Config struct {
	DBURL              string
	HFAPIKey           string
	HFBaseURL          string
	HFNERModel         string
	HFSumModel         string
	HFEmbModel         string
	ChromaURL          string
}

func NewConfig() *Config {
	return &Config{
		DBURL:      os.Getenv("DB_URL"),
		HFAPIKey:   os.Getenv("HF_API_KEY"),
		HFBaseURL:  os.Getenv("HF_BASE_URL"),
		HFNERModel: os.Getenv("HF_NER_MODEL"),
		HFSumModel: os.Getenv("HF_SUM_MODEL"),
		HFEmbModel: os.Getenv("HF_EMB_MODEL"),
		ChromaURL:  os.Getenv("CHROMA_URL"),
	}
}