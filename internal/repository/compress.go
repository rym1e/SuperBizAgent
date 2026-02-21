package repository

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"SuperBizAgent/utility/common"

	"github.com/cloudwego/eino/schema"
)

func CompressHistory(ctx context.Context, sessionID string, history []*schema.Message) ([]*schema.Message, error) {
	if len(history) < 10 {
		return history, nil
	}
	archiveDir := filepath.Join(common.FileDir, "archive")
	_ = os.MkdirAll(archiveDir, 0755)
	out := make([]*schema.Message, 0, len(history))
	for _, msg := range history {
		if msg.Role != schema.Tool || strings.TrimSpace(msg.Content) == "" {
			out = append(out, msg)
			continue
		}
		fileName := fmt.Sprintf("obs_%s_%d.txt", sessionID, time.Now().UnixNano())
		filePath := filepath.Join(archiveDir, fileName)
		_ = os.WriteFile(filePath, []byte(msg.Content), 0644)
		RecordAuditLog(ctx, sessionID, string(msg.Role), msg.Content, filePath)
		summary := summarizeText(msg.Content, 160)
		msg.Content = fmt.Sprintf("Observation summarized: %s\nArchived: %s", summary, filePath)
		out = append(out, msg)
	}
	return out, nil
}

func summarizeText(content string, max int) string {
	text := strings.TrimSpace(content)
	if len(text) <= max {
		return text
	}
	head := text[:max/2]
	tail := text[len(text)-(max/2):]
	return strings.TrimSpace(head) + " ... " + strings.TrimSpace(tail)
}
