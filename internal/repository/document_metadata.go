package repository

import (
	"context"
	"time"
)

func RecordDocumentMetadata(ctx context.Context, sessionID, fileName, filePath, fileType string) {
	db, err := GetDB(ctx)
	if err != nil || db == nil {
		return
	}
	record := &DocumentMetadata{
		SessionID: sessionID,
		FileName:  fileName,
		FilePath:  filePath,
		FileType:  fileType,
		CreatedAt: time.Now(),
	}
	go func() {
		_ = db.Create(record).Error
	}()
}
