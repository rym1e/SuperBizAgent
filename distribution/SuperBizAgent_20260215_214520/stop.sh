#!/bin/bash

echo
echo "========================================"
echo "  停止SuperBizAgent所有服务"
echo "========================================"
echo

echo "🛑 停止主服务..."
pkill -f superbizagent
if [ $? -eq 0 ]; then
    echo "✅ 主服务已停止"
else
    echo "ℹ️  主服务未运行"
fi

echo "🛑 停止基础设施服务..."
docker-compose down
if [ $? -eq 0 ]; then
    echo "✅ 基础设施服务已停止"
else
    echo "ℹ️  基础设施服务未运行"
fi

echo "🛑 停止PDF转换服务..."
cd marker-service
docker-compose down
cd ..
if [ $? -eq 0 ]; then
    echo "✅ PDF转换服务已停止"
else
    echo "ℹ️  PDF转换服务未运行"
fi

echo
echo "✅ 所有服务已停止"
echo
