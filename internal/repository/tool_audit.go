package repository

import (
	"context"
	"time"
)

func RecordToolAudit(ctx context.Context, sessionID, requestID, toolName, inputArgs, output string, isErr bool, latency time.Duration) {
	db, err := GetDB(ctx)
	if err != nil || db == nil {
		return
	}
	record := &ToolAuditLog{
		SessionID:    sessionID,
		RequestID:    requestID,
		ToolName:     toolName,
		InputArgs:    inputArgs,
		OutputResult: output,
		IsError:      isErr,
		LatencyMs:    latency.Milliseconds(),
		CreatedAt:    time.Now(),
	}
	go func() {
		_ = db.Create(record).Error
	}()
}
