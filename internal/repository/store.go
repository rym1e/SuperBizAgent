package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	dbOnce    sync.Once
	dbIns     *gorm.DB
	dbErr     error
	redisOnce sync.Once
	redisIns  *redis.Client
)

func GetDB(ctx context.Context) (*gorm.DB, error) {
	dbOnce.Do(func() {
		dsnVal, err := g.Cfg().Get(ctx, "postgres.dsn")
		if err != nil {
			dbErr = err
			return
		}
		dsn := dsnVal.String()
		if dsn == "" {
			dbErr = fmt.Errorf("postgres.dsn is empty")
			return
		}
		dbIns, dbErr = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if dbErr != nil {
			return
		}
		dbErr = dbIns.AutoMigrate(&SessionRecord{}, &MessageRecord{}, &ToolAuditLog{}, &AuditLog{}, &DocumentMetadata{})
	})
	return dbIns, dbErr
}

func GetRedis(ctx context.Context) (*redis.Client, error) {
	var err error
	redisOnce.Do(func() {
		addrVal, e := g.Cfg().Get(ctx, "redis.addr")
		if e != nil {
			err = e
			return
		}
		dbVal, _ := g.Cfg().Get(ctx, "redis.db")
		passVal, _ := g.Cfg().Get(ctx, "redis.password")
		redisIns = redis.NewClient(&redis.Options{
			Addr:     addrVal.String(),
			Password: passVal.String(),
			DB:       dbVal.Int(),
		})
	})
	return redisIns, err
}

func AppendMessage(ctx context.Context, sessionID string, msg *schema.Message) error {
	if sessionID == "" || msg == nil {
		return nil
	}
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	rdb, err := GetRedis(ctx)
	if err == nil && rdb != nil {
		redisKey := fmt.Sprintf("session:context:%s", sessionID)
		ttlHours := 24
		if v, e := g.Cfg().Get(ctx, "redis.ttl_hours"); e == nil && v.Int() > 0 {
			ttlHours = v.Int()
		}
		pipe := rdb.Pipeline()
		pipe.RPush(ctx, redisKey, msgBytes)
		pipe.Expire(ctx, redisKey, time.Duration(ttlHours)*time.Hour)
		_, _ = pipe.Exec(ctx)
	}
	db, err := GetDB(ctx)
	if err != nil || db == nil {
		return nil
	}
	go func() {
		metaBytes, _ := json.Marshal(msg.Extra)
		record := &MessageRecord{
			SessionID: sessionID,
			Role:      string(msg.Role),
			Content:   msg.Content,
			MetaInfo:  string(metaBytes),
			CreatedAt: time.Now(),
		}
		_ = db.Create(record).Error
	}()
	return nil
}

func LoadRecentMessages(ctx context.Context, sessionID string, limit int64) ([]*schema.Message, error) {
	if sessionID == "" {
		return []*schema.Message{}, nil
	}
	rdb, err := GetRedis(ctx)
	if err != nil || rdb == nil {
		return []*schema.Message{}, err
	}
	redisKey := fmt.Sprintf("session:context:%s", sessionID)
	rawMsgs, err := rdb.LRange(ctx, redisKey, -limit, -1).Result()
	if err != nil {
		return []*schema.Message{}, err
	}
	var messages []*schema.Message
	for _, raw := range rawMsgs {
		var msg schema.Message
		if e := json.Unmarshal([]byte(raw), &msg); e == nil {
			messages = append(messages, &msg)
		}
	}
	return messages, nil
}
