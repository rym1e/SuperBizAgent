#!/bin/bash

# SuperBizAgent PostgreSQL 备份和恢复脚本

set -e

# 配置变量
DB_NAME="superbiz_agent"
DB_USER=$(whoami)
BACKUP_DIR="./backups"
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")

# 创建备份目录
mkdir -p "$BACKUP_DIR"

case "$1" in
    backup)
        echo "📦 开始备份数据库: $DB_NAME"
        
        # 创建备份文件
        BACKUP_FILE="$BACKUP_DIR/${DB_NAME}_${TIMESTAMP}.sql"
        
        # 执行备份
        pg_dump -U "$DB_USER" -h localhost -p 5432 "$DB_NAME" > "$BACKUP_FILE"
        
        # 压缩备份文件
        gzip "$BACKUP_FILE"
        
        echo "✅ 数据库备份完成: ${BACKUP_FILE}.gz"
        echo "📁 备份位置: $BACKUP_DIR"
        ;;
        
    restore)
        if [ -z "$2" ]; then
            echo "❌ 请指定要恢复的备份文件"
            echo "用法: $0 restore <backup_file>"
            exit 1
        fi
        
        BACKUP_FILE="$2"
        
        if [ ! -f "$BACKUP_FILE" ]; then
            echo "❌ 备份文件不存在: $BACKUP_FILE"
            exit 1
        fi
        
        echo "🔄 开始恢复数据库: $DB_NAME"
        echo "⚠️  警告: 这将覆盖现有数据!"
        
        # 确认操作
        read -p "确定要继续吗? (yes/no): " confirm
        if [ "$confirm" != "yes" ]; then
            echo "❌ 操作已取消"
            exit 1
        fi
        
        # 如果是压缩文件，先解压
        if [[ "$BACKUP_FILE" == *.gz ]]; then
            gunzip -c "$BACKUP_FILE" | psql -U "$DB_USER" -d "$DB_NAME"
        else
            psql -U "$DB_USER" -d "$DB_NAME" -f "$BACKUP_FILE"
        fi
        
        echo "✅ 数据库恢复完成"
        ;;
        
    list)
        echo "📋 可用的备份文件:"
        ls -la "$BACKUP_DIR"/*.sql* 2>/dev/null || echo "未找到备份文件"
        ;;
        
    clean)
        echo "🧹 清理旧备份文件"
        read -p "请输入要保留的天数 (默认7天): " days
        days=${days:-7}
        
        find "$BACKUP_DIR" -name "*.sql.gz" -mtime +$days -delete
        echo "✅ 已清理 $days 天前的备份文件"
        ;;
        
    *)
        echo "SuperBizAgent PostgreSQL 数据库管理工具"
        echo ""
        echo "用法:"
        echo "  $0 backup          - 备份数据库"
        echo "  $0 restore <file>  - 恢复数据库"
        echo "  $0 list            - 列出备份文件"
        echo "  $0 clean           - 清理旧备份"
        echo ""
        echo "配置信息:"
        echo "  数据库: $DB_NAME"
        echo "  用户: $DB_USER"
        echo "  备份目录: $BACKUP_DIR"
        exit 1
        ;;
esac