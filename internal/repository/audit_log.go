package repository

import (
	"context"
	"time"
)

func RecordAuditLog(ctx context.Context, sessionID, role, content, filePath string) {
	db, err := GetDB(ctx)
	if err != nil || db == nil {
		return
	}
	record := &AuditLog{
		SessionID: sessionID,
		Role:      role,
		Content:   content,
		FilePath:  filePath,
		CreatedAt: time.Now(),
	}
	go func() {
		_ = db.Create(record).Error
	}()
}
