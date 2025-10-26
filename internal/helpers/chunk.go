package helpers

import "strings"

func ChunkText(text string, maxChunkSize int) []string {
	if len(text) == 0 {
		return []string{}
	}

	words := strings.Fields(text)
	var chunks []string
	var currentChunk string

	for _, word := range words {
		if len(currentChunk)+len(word)+1 > maxChunkSize {
			chunks = append(chunks, currentChunk)
			currentChunk = word
		} else {
			if currentChunk == "" {
				currentChunk = word
			} else {
				currentChunk += " " + word
			}
		}
	}

	if currentChunk != "" {
		chunks = append(chunks, currentChunk)
	}

	return chunks
}
