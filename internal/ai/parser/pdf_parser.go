package parser

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"SuperBizAgent/internal/repository"
	"github.com/cloudwego/eino/components/document/parser"
	"github.com/cloudwego/eino/schema"
	"github.com/gen2brain/go-fitz"
	"github.com/ledongthuc/pdf"
)

type PDFParser struct{}

func (p PDFParser) Parse(ctx context.Context, reader io.Reader, opts ...parser.Option) ([]*schema.Document, error) {
	opt := parser.GetCommonOptions(&parser.Options{}, opts...)
	content, err := readPDFContent(ctx, reader, opt.URI)
	if err != nil {
		return nil, err
	}

	sessionID, _ := ctx.Value("session_id").(string)

	tmpDir := filepath.Join(os.TempDir(), "superbiz_documents")
	os.MkdirAll(tmpDir, 0755)

	fileName := filepath.Base(opt.URI)
	if fileName == "." || fileName == "" {
		fileName = "document.pdf"
	}
	mdFileName := fileName + ".md"
	mdFilePath := filepath.Join(tmpDir, mdFileName)

	if err := os.WriteFile(mdFilePath, []byte(content), 0644); err != nil {
		return nil, err
	}

	repository.RecordDocumentMetadata(ctx, sessionID, mdFileName, mdFilePath, "pdf")

	meta := map[string]any{
		"_source": opt.URI,
	}
	for k, v := range opt.ExtraMeta {
		meta[k] = v
	}
	doc := &schema.Document{
		Content:  fmt.Sprintf("[File: %s, Path: %s]", mdFileName, mdFilePath),
		MetaData: meta,
	}
	return []*schema.Document{doc}, nil
}

func readPDFContent(ctx context.Context, reader io.Reader, uri string) (string, error) {
	data, err := readPDFBytes(reader, uri)
	if err != nil {
		return "", err
	}
	pdfReader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	content, err := readPlainText(pdfReader)
	if err != nil {
		return "", err
	}
	if shouldTryOCR(content) {
		ocrContent, err := readOCRText(ctx, data)
		if err == nil && strings.TrimSpace(ocrContent) != "" {
			return ocrContent, nil
		}
	}
	return content, nil
}

func readPlainText(pdfReader *pdf.Reader) (string, error) {
	plainReader, err := pdfReader.GetPlainText()
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	_, err = buf.ReadFrom(plainReader)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

func readPDFBytes(reader io.Reader, uri string) ([]byte, error) {
	if uri != "" {
		data, err := os.ReadFile(uri)
		if err == nil {
			return data, nil
		}
	}
	return io.ReadAll(reader)
}

func shouldTryOCR(content string) bool {
	return len(strings.TrimSpace(content)) < 20
}

func readOCRText(ctx context.Context, data []byte) (string, error) {
	if _, err := exec.LookPath("tesseract"); err != nil {
		return "", err
	}
	doc, err := fitz.NewFromMemory(data)
	if err != nil {
		return "", err
	}
	defer doc.Close()
	tmpDir, err := os.MkdirTemp("", "pdf-ocr-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)
	var buf strings.Builder
	for i := 0; i < doc.NumPage(); i++ {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}
		img, err := doc.Image(i)
		if err != nil {
			continue
		}
		imgPath := filepath.Join(tmpDir, "page-"+strconv.Itoa(i)+".png")
		imgFile, err := os.Create(imgPath)
		if err != nil {
			continue
		}
		err = png.Encode(imgFile, img)
		_ = imgFile.Close()
		if err != nil {
			continue
		}
		cmd := exec.CommandContext(ctx, "tesseract", imgPath, "stdout", "--dpi", "300")
		out, err := cmd.Output()
		if err != nil {
			continue
		}
		buf.Write(out)
		buf.WriteString("\n")
	}
	return buf.String(), nil
}
