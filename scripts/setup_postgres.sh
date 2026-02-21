#!/bin/bash

# SuperBizAgent PostgreSQL 设置脚本
# 用于初始化和配置 PostgreSQL 数据库

set -e

# 配置变量
DB_NAME="superbiz_agent"
DB_USER=$(whoami)
DB_HOST="localhost"
DB_PORT="5432"

echo "🚀 开始设置 SuperBizAgent PostgreSQL 数据库..."

# 检查 PostgreSQL 是否运行
echo "🔍 检查 PostgreSQL 服务状态..."
if ! pg_isready -h $DB_HOST -p $DB_PORT -U $DB_USER > /dev/null 2>&1; then
    echo "❌ PostgreSQL 服务未运行，请先启动服务:"
    echo "   brew services start postgresql@14"
    exit 1
fi

echo "✅ PostgreSQL 服务正在运行"

# 创建数据库
echo "🗄️  创建数据库: $DB_NAME"
createdb -U $DB_USER $DB_NAME 2>/dev/null || echo "⚠️  数据库 $DB_NAME 可能已存在"

# 执行初始化脚本
echo "📝 执行数据库初始化脚本..."
psql -U $DB_USER -d $DB_NAME -f ./scripts/init_postgres.sql

# 验证表结构
echo "🔍 验证数据库表结构..."
psql -U $DB_USER -d $DB_NAME -c "\dt"

# 测试连接
echo "🧪 测试数据库连接..."
psql -U $DB_USER -d $DB_NAME -c "SELECT '✅ PostgreSQL 数据库设置成功!' as status;"

echo "🎉 PostgreSQL 设置完成!"
echo ""
echo "📊 数据库信息:"
echo "   数据库名: $DB_NAME"
echo "   主机: $DB_HOST"
echo "   端口: $DB_PORT"
echo "   用户: $DB_USER"
echo ""
echo "🔧 下一步:"
echo "   1. 更新 config.yaml 中的数据库配置"
echo "   2. 启动 SuperBizAgent 应用程序"
echo "   3. 验证数据持久化功能"

exit 0