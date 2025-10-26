package helpers

import (
	"bytes"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ledongthuc/pdf"
)

func cleanText(s string) string {
	re := regexp.MustCompile(`[^\x20-\x7E\s]+`)
	cleaned := re.ReplaceAllString(s, "")
	return strings.TrimSpace(cleaned)
}

func ParsePDF(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var buf bytes.Buffer
	totalPages := r.NumPage()

	for i := 1; i <= totalPages; i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}

		text, err := p.GetPlainText(nil)
		if err != nil {
			log.Printf("[PDF] Error reading page %d: %v", i, err)
			continue
		}
		buf.WriteString(text)
	}

	text := cleanText(buf.String())
	log.Printf("[PDF] Extracted text length: %d", len(text))

	if len(text) == 0 {
		return "", fmt.Errorf("no readable text found")
	}

	return text, nil
}

func IsPDF(filename string) bool {
	return strings.EqualFold(filepath.Ext(filename), ".pdf")
}
