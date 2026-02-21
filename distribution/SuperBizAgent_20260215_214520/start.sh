#!/bin/bash

echo
echo "╔══════════════════════════════════════════════════════════════╗"
echo "║                    SuperBizAgent 智能助手                    ║"
echo "║                        一键启动程序                          ║"
echo "╚══════════════════════════════════════════════════════════════╝"
echo

# 检查Docker
echo "🔍 检查Docker环境..."
if ! command -v docker &> /dev/null; then
    echo "❌ 错误: 未检测到Docker"
    echo "   请先安装Docker: https://docs.docker.com/get-docker/"
    exit 1
fi

if ! docker info &> /dev/null; then
    echo "❌ 错误: Docker未运行"
    echo "   请先启动Docker服务"
    exit 1
fi

echo "✅ Docker环境正常"
echo

# 检查端口占用
echo "🔍 检查端口占用情况..."
check_port() {
    local port=$1
    local service=$2
    if netstat -tuln | grep -q ":$port "; then
        echo "   ⚠️  端口$port ($service) 已被占用"
    else
        echo "   ✅ 端口$port ($service) 可用"
    fi
}

check_port 6872 "主服务"
check_port 19530 "Milvus"
check_port 8000 "Attu"
check_port 8002 "PDF转换"
echo

# 启动基础设施服务
echo "🚀 启动基础设施服务..."
docker-compose up -d
if [ $? -ne 0 ]; then
    echo "❌ 基础设施启动失败"
    exit 1
fi

echo "✅ 基础设施服务启动完成"
echo

# 等待服务就绪
echo "⏳ 等待服务初始化 (约60秒)..."
sleep 60

# 启动Marker服务
echo "🚀 启动PDF转换服务..."
cd marker-service
docker-compose up -d
if [ $? -eq 0 ]; then
    echo "✅ PDF转换服务启动完成"
else
    echo "⚠️  PDF转换服务启动失败，继续启动主服务..."
fi
cd ..

# 等待Marker服务
sleep 30

# 启动主服务
echo "🚀 启动SuperBizAgent主服务..."
echo
echo "========================================"
echo "  SuperBizAgent 正在启动..."
echo "========================================"
echo "访问地址:"
echo "  🌐 前端界面: http://localhost:6872"
echo "  🗄️  Milvus管理: http://localhost:8000"  
echo "  📄 PDF转换: http://localhost:8002"
echo "  📊 Milvus数据库: localhost:19530"
echo "========================================"
echo
echo "按 Ctrl+C 可以停止所有服务"
echo

./superbizagent &

echo
echo "✅ SuperBizAgent 启动完成!"
echo
echo "提示: 可以最小化此终端窗口让程序在后台运行"
echo "      要完全停止服务，请运行 stop.sh"
echo

# 保持进程运行
wait
