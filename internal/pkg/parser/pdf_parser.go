package parser

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/cloudwego/eino-ext/components/document/parser/pdf"
	"github.com/cloudwego/eino/schema"
)

func ParsePDF(ctx context.Context, path string) ([]*schema.Document, error) {
	pdfParser, err := pdf.NewPDFParser(ctx, &pdf.Config{
		ToPages: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to init pdf parser: %w", err)
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", path, err)
	}
	defer file.Close()

	docs, err := pdfParser.Parse(ctx, file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse pdf content: %w", err)
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("pdf file parsed empty content")
	}

	hasNonEmpty := false
	for i, doc := range docs {
		if doc.MetaData == nil {
			doc.MetaData = make(map[string]any)
		}
		doc.MetaData["page_number"] = i + 1
		doc.MetaData["file_path"] = path
		if strings.TrimSpace(doc.Content) != "" {
			hasNonEmpty = true
		}
	}

	if !hasNonEmpty {
		return nil, fmt.Errorf("pdf file parsed empty content")
	}

	return docs, nil
}
