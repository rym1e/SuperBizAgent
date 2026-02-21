package repository

import (
	"context"
	"fmt"
	"time"
)

// DatabaseHealthChecker 数据库健康检查器
type DatabaseHealthChecker struct {
	manager *DatabaseManager
}

// NewDatabaseHealthChecker 创建新的健康检查器
func NewDatabaseHealthChecker() *DatabaseHealthChecker {
	return &DatabaseHealthChecker{
		manager: GetDatabaseManager(),
	}
}

// CheckHealth 检查数据库健康状态
func (dhc *DatabaseHealthChecker) CheckHealth(ctx context.Context) *HealthStatus {
	status := &HealthStatus{
		Timestamp: time.Now(),
	}

	// 检查数据库连接
	if err := dhc.manager.HealthCheck(ctx); err != nil {
		status.Status = "ERROR"
		status.Message = fmt.Sprintf("数据库连接失败: %v", err)
		return status
	}

	// 获取数据库统计信息
	stats, err := dhc.manager.GetStats()
	if err != nil {
		status.Status = "WARNING"
		status.Message = fmt.Sprintf("无法获取数据库统计信息: %v", err)
	} else {
		status.Status = "OK"
		status.Message = "数据库运行正常"
		status.Details = stats
	}

	return status
}

// HealthStatus 健康状态结构
type HealthStatus struct {
	Status    string                 `json:"status"`    // OK, WARNING, ERROR
	Message   string                 `json:"message"`   // 状态描述
	Timestamp time.Time              `json:"timestamp"` // 检查时间
	Details   map[string]interface{} `json:"details"`   // 详细信息
}

// DatabaseMonitor 数据库监控器
type DatabaseMonitor struct {
	checker *DatabaseHealthChecker
	ticker  *time.Ticker
	stopCh  chan struct{}
}

// NewDatabaseMonitor 创建新的数据库监控器
func NewDatabaseMonitor(interval time.Duration) *DatabaseMonitor {
	return &DatabaseMonitor{
		checker: NewDatabaseHealthChecker(),
		ticker:  time.NewTicker(interval),
		stopCh:  make(chan struct{}),
	}
}

// Start 启动监控
func (dm *DatabaseMonitor) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case <-dm.ticker.C:
				status := dm.checker.CheckHealth(ctx)
				dm.handleHealthStatus(status)
			case <-dm.stopCh:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}

// Stop 停止监控
func (dm *DatabaseMonitor) Stop() {
	close(dm.stopCh)
	dm.ticker.Stop()
}

// handleHealthStatus 处理健康状态
func (dm *DatabaseMonitor) handleHealthStatus(status *HealthStatus) {
	switch status.Status {
	case "ERROR":
		// 记录错误日志
		fmt.Printf("🚨 数据库健康检查失败 [%s]: %s\n", 
			status.Timestamp.Format("2006-01-02 15:04:05"), status.Message)
	case "WARNING":
		// 记录警告日志
		fmt.Printf("⚠️  数据库健康检查警告 [%s]: %s\n", 
			status.Timestamp.Format("2006-01-02 15:04:05"), status.Message)
	default:
		// 正常状态，可以记录详细统计信息
		if status.Details != nil {
			fmt.Printf("✅ 数据库健康检查正常 [%s]: 连接数=%v, 空闲=%v, 使用中=%v\n",
				status.Timestamp.Format("2006-01-02 15:04:05"),
				status.Details["open_connections"],
				status.Details["idle"],
				status.Details["in_use"])
		}
	}
}

// GetLatestHealth 获取最新健康状态
func (dhc *DatabaseHealthChecker) GetLatestHealth(ctx context.Context) *HealthStatus {
	return dhc.CheckHealth(ctx)
}