package repository

import "time"

type SessionRecord struct {
	ID        string    `gorm:"primaryKey;type:varchar(64)"`
	UserID    string    `gorm:"index;type:varchar(64)"`
	Title     string    `gorm:"type:varchar(255)"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (SessionRecord) TableName() string {
	return "sessions"
}

type MessageRecord struct {
	ID        uint      `gorm:"primaryKey"`
	SessionID string    `gorm:"index;type:varchar(64)"`
	Role      string    `gorm:"type:varchar(32)"`
	Content   string    `gorm:"type:text"`
	MetaInfo  string    `gorm:"type:jsonb"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (MessageRecord) TableName() string {
	return "messages"
}

type ToolAuditLog struct {
	ID           uint      `gorm:"primaryKey"`
	SessionID    string    `gorm:"index;type:varchar(64)"`
	RequestID    string    `gorm:"index;type:varchar(64)"`
	ToolName     string    `gorm:"index;type:varchar(255)"`
	InputArgs    string    `gorm:"type:jsonb"`
	OutputResult string    `gorm:"type:text"`
	IsError      bool      `gorm:"index"`
	LatencyMs    int64     `gorm:"type:bigint"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
}

func (ToolAuditLog) TableName() string {
	return "tool_calls"
}

type AuditLog struct {
	ID        uint      `gorm:"primaryKey"`
	SessionID string    `gorm:"index;type:varchar(64)"`
	Role      string    `gorm:"type:varchar(32)"`
	Content   string    `gorm:"type:text"`
	FilePath  string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}

type DocumentMetadata struct {
	ID         uint      `gorm:"primaryKey"`
	SessionID  string    `gorm:"index;type:varchar(64)"`
	FileName   string    `gorm:"type:varchar(255)"`
	FilePath   string    `gorm:"type:text"`
	FileType   string    `gorm:"type:varchar(32)"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
}

func (DocumentMetadata) TableName() string {
	return "document_metadata"
}
