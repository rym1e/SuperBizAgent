#!/bin/bash

# Marker 服务启动脚本

echo "🚀 启动 Marker 文档转换服务..."

# 激活虚拟环境
if [ -d "venv" ]; then
    echo "激活虚拟环境..."
    source venv/bin/activate
elif [ -d ".venv" ]; then
    echo "激活虚拟环境..."
    source .venv/bin/activate
else
    echo "⚠️ 未找到虚拟环境，使用系统 Python"
fi

# 设置环境变量（可选）
# export TORCH_DEVICE=cuda  # 如果有 GPU
# export GOOGLE_API_KEY="your-api-key"  # 如果使用 LLM

# 启动服务
echo "启动服务..."
python main.py
