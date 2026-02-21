package repository

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DatabaseManager 数据库管理器
type DatabaseManager struct {
	db   *gorm.DB
	once sync.Once
	err  error
}

var (
	dbManager *DatabaseManager
	dbOnce    sync.Once
)

// GetDatabaseManager 获取数据库管理器实例
func GetDatabaseManager() *DatabaseManager {
	dbOnce.Do(func() {
		dbManager = &DatabaseManager{}
	})
	return dbManager
}

// Init 初始化数据库连接
func (dm *DatabaseManager) Init(ctx context.Context) error {
	dm.once.Do(func() {
		// 临时使用硬编码的正确配置进行测试
		host := "localhost"
		port := 5432
		user := "ryme"
		dbname := "superbiz_agent"
		sslmode := "disable"

		// 构建简化的 DSN
		dsn := fmt.Sprintf("host=%s user=%s dbname=%s port=%d sslmode=%s",
			host, user, dbname, port, sslmode)
		
		// 调试输出
		log.Printf("DEBUG: Connecting with DSN: host=%s user=%s dbname=%s port=%d", host, user, dbname, port)
		log.Printf("DEBUG: Full DSN string: %s", dsn)

		// 配置 GORM
		config := &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent), // 减少日志输出
		}

		// 连接数据库
		db, err := gorm.Open(postgres.Open(dsn), config)
		if err != nil {
			dm.err = fmt.Errorf("failed to connect to database: %w", err)
			return
		}

		// 配置连接池
		sqlDB, err := db.DB()
		if err != nil {
			dm.err = fmt.Errorf("failed to get sql.DB: %w", err)
			return
		}

		// 设置连接池参数
		sqlDB.SetMaxIdleConns(10)           // 最大空闲连接数
		sqlDB.SetMaxOpenConns(100)          // 最大打开连接数
		sqlDB.SetConnMaxLifetime(time.Hour) // 连接最大生存时间

		// 暂时禁用自动迁移来测试基本连接
		// if err := dm.autoMigrate(db); err != nil {
		// 	dm.err = fmt.Errorf("failed to auto migrate: %w", err)
		// 	return
		// }

		dm.db = db
		log.Printf("✅ PostgreSQL 数据库连接成功: %s:%d/%s", host, port, dbname)
	})

	return dm.err
}

// autoMigrate 自动迁移数据库表结构
func (dm *DatabaseManager) autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&SessionRecord{},
		&MessageRecord{},
		&ToolAuditLog{},
		&AuditLog{},
		&DocumentMetadata{},
	)
}

// GetDB 获取数据库实例
func (dm *DatabaseManager) GetDB() (*gorm.DB, error) {
	if dm.err != nil {
		return nil, dm.err
	}
	if dm.db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	return dm.db, nil
}

// Close 关闭数据库连接
func (dm *DatabaseManager) Close() error {
	if dm.db != nil {
		sqlDB, err := dm.db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

// HealthCheck 健康检查
func (dm *DatabaseManager) HealthCheck(ctx context.Context) error {
	db, err := dm.GetDB()
	if err != nil {
		return err
	}

	// 执行简单的查询来检查连接
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	return sqlDB.PingContext(ctx)
}

// GetStats 获取数据库统计信息
func (dm *DatabaseManager) GetStats() (map[string]interface{}, error) {
	db, err := dm.GetDB()
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	stats := sqlDB.Stats()
	
	return map[string]interface{}{
		"max_open_connections": stats.MaxOpenConnections,
		"open_connections":     stats.OpenConnections,
		"in_use":              stats.InUse,
		"idle":                stats.Idle,
		"wait_count":          stats.WaitCount,
		"wait_duration":       stats.WaitDuration,
		"max_idle_closed":     stats.MaxIdleClosed,
		"max_lifetime_closed": stats.MaxLifetimeClosed,
	}, nil
}