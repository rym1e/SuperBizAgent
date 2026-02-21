#!/bin/bash

# SuperBizAgent 服务管理脚本

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MARKER_DIR="$SCRIPT_DIR/marker-service"
MILVUS_DIR="$SCRIPT_DIR/milvus"

show_help() {
    echo "SuperBizAgent 服务管理工具"
    echo ""
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  start-marker    启动 Marker PDF 转换服务"
    echo "  stop-marker     停止 Marker PDF 转换服务"
    echo "  start-milvus    启动 Milvus 向量数据库"
    echo "  stop-milvus     停止 Milvus 向量数据库"
    echo "  start-all       启动所有服务"
    echo "  stop-all        停止所有服务"
    echo "  status          查看所有服务状态"
    echo "  logs-marker     查看 Marker 服务日志"
    echo "  logs-milvus     查看 Milvus 服务日志"
    echo "  help            显示此帮助信息"
    echo ""
}

start_marker_service() {
    echo "🚀 启动 Marker PDF 转换服务..."
    cd "$MARKER_DIR" || exit 1
    
    # 创建必要的目录
    mkdir -p pdf_trans_markdown output
    
    # 启动服务
    docker-compose up -d
    
    if [ $? -eq 0 ]; then
        echo "✅ Marker 服务启动成功!"
        echo "📊 访问地址: http://localhost:8002"
        echo "📝 API 文档: http://localhost:8002/docs"
    else
        echo "❌ Marker 服务启动失败!"
        exit 1
    fi
}

stop_marker_service() {
    echo "🛑 停止 Marker PDF 转换服务..."
    cd "$MARKER_DIR" || exit 1
    docker-compose down
    echo "✅ Marker 服务已停止"
}

start_milvus_service() {
    echo "🚀 启动 Milvus 向量数据库..."
    cd "$MILVUS_DIR" || exit 1
    
    # 创建数据卷目录
    mkdir -p volumes/{etcd,minio,milvus}
    
    # 启动服务
    docker-compose up -d
    
    if [ $? -eq 0 ]; then
        echo "✅ Milvus 服务启动成功!"
        echo "📊 Milvus API: http://localhost:19530"
        echo "🖥️  Attu 管理界面: http://localhost:8000"
        echo "📁 MinIO 控制台: http://localhost:9001 (用户: minioadmin, 密码: minioadmin)"
    else
        echo "❌ Milvus 服务启动失败!"
        exit 1
    fi
}

stop_milvus_service() {
    echo "🛑 停止 Milvus 向量数据库..."
    cd "$MILVUS_DIR" || exit 1
    docker-compose down
    echo "✅ Milvus 服务已停止"
}

show_status() {
    echo "📋 服务状态检查:"
    echo ""
    
    echo "🔍 Marker 服务状态:"
    cd "$MARKER_DIR" || exit 1
    docker-compose ps
    
    echo ""
    echo "🔍 Milvus 服务状态:"
    cd "$MILVUS_DIR" || exit 1
    docker-compose ps
}

show_logs_marker() {
    echo "📄 Marker 服务日志:"
    cd "$MARKER_DIR" || exit 1
    docker-compose logs -f
}

show_logs_milvus() {
    echo "📄 Milvus 服务日志:"
    cd "$MILVUS_DIR" || exit 1
    docker-compose logs -f
}

case "$1" in
    start-marker)
        start_marker_service
        ;;
    stop-marker)
        stop_marker_service
        ;;
    start-milvus)
        start_milvus_service
        ;;
    stop-milvus)
        stop_milvus_service
        ;;
    start-all)
        echo "🚀 启动所有服务..."
        start_milvus_service
        sleep 10  # 等待 Milvus 启动完成
        start_marker_service
        echo "✅ 所有服务启动完成!"
        ;;
    stop-all)
        echo "🛑 停止所有服务..."
        stop_marker_service
        stop_milvus_service
        echo "✅ 所有服务已停止"
        ;;
    status)
        show_status
        ;;
    logs-marker)
        show_logs_marker
        ;;
    logs-milvus)
        show_logs_milvus
        ;;
    help|"")
        show_help
        ;;
    *)
        echo "❌ 未知选项: $1"
        show_help
        exit 1
        ;;
esac