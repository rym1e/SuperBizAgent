package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 直接测试连接字符串
	dsn := "host=localhost user=ryme dbname=superbiz_agent port=5432 sslmode=disable TimeZone=Asia/Shanghai"
	
	fmt.Println("测试连接字符串:", dsn)
	
	// 尝试连接
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("连接失败:", err)
	}
	
	fmt.Println("✅ 连接成功!")
	
	// 测试简单查询
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("获取 sql.DB 失败:", err)
	}
	
	err = sqlDB.Ping()
	if err != nil {
		log.Fatal("Ping 失败:", err)
	}
	
	fmt.Println("✅ Ping 成功!")
	
	// 显示版本信息
	var version string
	db.Raw("SELECT version()").Scan(&version)
	fmt.Println("PostgreSQL 版本:", version)
}