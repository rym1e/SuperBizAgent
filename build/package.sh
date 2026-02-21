#!/bin/bash

# SuperBizAgent 一体化打包脚本
# 支持Windows/Linux/macOS多平台打包

set -e

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BUILD_DIR="${PROJECT_ROOT}/dist"
VERSION=$(date +%Y%m%d-%H%M%S)

echo "🚀 SuperBizAgent 打包工具"
echo "========================"
echo "项目目录: ${PROJECT_ROOT}"
echo "构建目录: ${BUILD_DIR}"
echo "版本号: ${VERSION}"
echo

# 创建构建目录
mkdir -p "${BUILD_DIR}"

# 函数：编译Go后端
build_backend() {
    echo "🔨 编译Go后端..."
    
    cd "${PROJECT_ROOT}"
    
    # 编译不同平台的可执行文件
    echo "  - 编译Windows版本..."
    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o "${BUILD_DIR}/superbizagent-windows-amd64.exe" .
    
    echo "  - 编译Linux版本..."
    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o "${BUILD_DIR}/superbizagent-linux-amd64" .
    
    echo "  - 编译macOS版本..."
    GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o "${BUILD_DIR}/superbizagent-darwin-amd64" .
    
    echo "✅ 后端编译完成"
}

# 函数：准备前端资源
prepare_frontend() {
    echo "🌐 准备前端资源..."
    
    FRONTEND_DIR="${BUILD_DIR}/frontend"
    mkdir -p "${FRONTEND_DIR}"
    
    # 复制前端文件
    cp -r "${PROJECT_ROOT}/SuperBizAgentFrontend/"* "${FRONTEND_DIR}/" 2>/dev/null || true
    
    # 移除开发相关文件
    rm -f "${FRONTEND_DIR}/package-lock.json"
    rm -f "${FRONTEND_DIR}/.gitignore"
    
    echo "✅ 前端资源准备完成"
}

# 函数：准备配置文件
prepare_configs() {
    echo "⚙️  准备配置文件..."
    
    CONFIG_DIR="${BUILD_DIR}/config"
    mkdir -p "${CONFIG_DIR}"
    
    # 复制配置文件
    if [ -f "${PROJECT_ROOT}/manifest/config/config.yaml" ]; then
        cp "${PROJECT_ROOT}/manifest/config/config.yaml" "${CONFIG_DIR}/"
    fi
    
    echo "✅ 配置文件准备完成"
}

# 函数：准备Docker资源
prepare_docker() {
    echo "🐳 准备Docker资源..."
    
    DOCKER_DIR="${BUILD_DIR}/docker"
    mkdir -p "${DOCKER_DIR}"
    
    # 复制Docker Compose文件
    if [ -f "${PROJECT_ROOT}/manifest/docker/docker-compose.yml" ]; then
        cp "${PROJECT_ROOT}/manifest/docker/docker-compose.yml" "${DOCKER_DIR}/"
    fi
    
    if [ -f "${PROJECT_ROOT}/manifest/marker-service/docker-compose.yml" ]; then
        cp "${PROJECT_ROOT}/manifest/marker-service/docker-compose.yml" "${DOCKER_DIR}/marker-docker-compose.yml"
    fi
    
    # 复制Marker服务代码
    if [ -d "${PROJECT_ROOT}/manifest/marker-service" ]; then
        cp -r "${PROJECT_ROOT}/manifest/marker-service" "${DOCKER_DIR}/"
        # 移除不必要的文件
        rm -f "${DOCKER_DIR}/marker-service/.gitignore"
    fi
    
    echo "✅ Docker资源准备完成"
}

# 函数：创建启动脚本
create_scripts() {
    echo "📝 创建启动脚本..."
    
    # Windows启动脚本
    cat > "${BUILD_DIR}/start-windows.bat" << 'EOF'
@echo off
title SuperBizAgent 启动器

echo ========================================
echo   SuperBizAgent 智能助手启动器
echo ========================================
echo.

REM 检查Docker是否运行
echo 🔍 检查Docker环境...
docker info >nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ 错误: Docker未运行或未安装
    echo 请先启动Docker Desktop
    pause
    exit /b 1
)

echo ✅ Docker环境正常

REM 启动基础设施服务
echo 🚀 启动基础设施服务...
cd docker
docker-compose up -d
if %errorlevel% neq 0 (
    echo ❌ 基础设施启动失败
    pause
    exit /b 1
)

echo ✅ 基础设施启动完成

REM 等待服务就绪
echo ⏳ 等待服务启动...
timeout /t 30 /nobreak >nul

REM 启动Marker服务
echo 🚀 启动PDF转换服务...
docker-compose -f marker-docker-compose.yml up -d
if %errorlevel% neq 0 (
    echo ❌ Marker服务启动失败
    pause
    exit /b 1
)

echo ✅ PDF转换服务启动完成

REM 等待Marker服务就绪
timeout /t 30 /nobreak >nul

REM 启动主服务
echo 🚀 启动主服务...
cd ..
start "" "superbizagent-windows-amd64.exe"

echo ✅ 主服务启动完成

echo.
echo ========================================
echo   SuperBizAgent 启动成功!
echo ========================================
echo 访问地址:
echo   前端界面: http://localhost:6872
echo   Milvus管理: http://localhost:8000
echo   Marker服务: http://localhost:8002
echo.

pause
EOF

    # Linux/macOS启动脚本
    cat > "${BUILD_DIR}/start.sh" << 'EOF'
#!/bin/bash

echo "========================================"
echo "  SuperBizAgent 智能助手启动器"
echo "========================================"
echo

# 检查Docker是否运行
echo "🔍 检查Docker环境..."
if ! command -v docker &> /dev/null; then
    echo "❌ 错误: Docker未安装"
    echo "请先安装Docker"
    exit 1
fi

if ! docker info &> /dev/null; then
    echo "❌ 错误: Docker未运行"
    echo "请先启动Docker服务"
    exit 1
fi

echo "✅ Docker环境正常"

# 启动基础设施服务
echo "🚀 启动基础设施服务..."
cd docker
docker-compose up -d
if [ $? -ne 0 ]; then
    echo "❌ 基础设施启动失败"
    exit 1
fi

echo "✅ 基础设施启动完成"

# 等待服务就绪
echo "⏳ 等待服务启动..."
sleep 30

# 启动Marker服务
echo "🚀 启动PDF转换服务..."
docker-compose -f marker-docker-compose.yml up -d
if [ $? -ne 0 ]; then
    echo "❌ Marker服务启动失败"
    exit 1
fi

echo "✅ PDF转换服务启动完成"

# 等待Marker服务就绪
sleep 30

# 启动主服务
echo "🚀 启动主服务..."
cd ..
./superbizagent-$(uname -s | tr '[:upper:]' '[:lower:]')-amd64 &

echo "✅ 主服务启动完成"

echo
echo "========================================"
echo "  SuperBizAgent 启动成功!"
echo "========================================"
echo "访问地址:"
echo "  前端界面: http://localhost:6872"
echo "  Milvus管理: http://localhost:8000"
echo "  Marker服务: http://localhost:8002"
echo

# 等待用户按键退出
read -p "按回车键退出..." 
EOF

    chmod +x "${BUILD_DIR}/start.sh"
    
    # 创建README文件
    cat > "${BUILD_DIR}/README.md" << EOF
# SuperBizAgent 智能助手

版本: ${VERSION}

## 系统要求

- Docker Desktop (Windows/macOS) 或 Docker Engine (Linux)
- 至少4GB内存
- 至少2GB磁盘空间

## 快速开始

### Windows
双击运行 \`start-windows.bat\`

### Linux/macOS
运行 \`./start.sh\`

## 访问地址

- 前端界面: http://localhost:6872
- Milvus管理界面: http://localhost:8000
- PDF转换服务: http://localhost:8002

## 目录结构

\`\`\`
superbizagent/
├── superbizagent-windows-amd64.exe  # Windows可执行文件
├── superbizagent-linux-amd64        # Linux可执行文件
├── superbizagent-darwin-amd64       # macOS可执行文件
├── frontend/                        # 前端静态文件
├── config/                          # 配置文件
├── docker/                          # Docker资源
├── start-windows.bat                # Windows启动脚本
├── start.sh                         # Linux/macOS启动脚本
└── README.md                        # 本文件
\`\`\`

## 功能特性

- 🤖 智能对话机器人
- 📄 PDF文档转换与索引
- 🔍 向量搜索与知识问答
- 📊 系统监控与告警处理
- 💾 Milvus向量数据库支持

## 技术栈

- 后端: Go + GoFrame + Eino AI框架
- 前端: HTML5 + CSS3 + JavaScript
- 数据库: Milvus向量数据库
- 基础设施: Docker + Etcd + Minio
- PDF处理: Marker PDF转换器

## 故障排除

如果遇到问题，请检查:

1. Docker是否正常运行
2. 端口是否被占用 (6872, 8000, 8002, 19530, 9091)
3. 磁盘空间是否充足
4. 内存是否足够

EOF

    echo "✅ 启动脚本创建完成"
}

# 函数：创建压缩包
create_archive() {
    echo "📦 创建发布包..."
    
    cd "${BUILD_DIR}"
    
    # 创建不同平台的压缩包
    echo "  - 创建Windows发布包..."
    zip -r "superbizagent-windows-${VERSION}.zip" \
        superbizagent-windows-amd64.exe \
        frontend/ \
        config/ \
        docker/ \
        start-windows.bat \
        README.md
    
    echo "  - 创建Linux发布包..."
    tar -czf "superbizagent-linux-${VERSION}.tar.gz" \
        superbizagent-linux-amd64 \
        frontend/ \
        config/ \
        docker/ \
        start.sh \
        README.md
    
    echo "  - 创建macOS发布包..."
    tar -czf "superbizagent-macos-${VERSION}.tar.gz" \
        superbizagent-darwin-amd64 \
        frontend/ \
        config/ \
        docker/ \
        start.sh \
        README.md
    
    echo "✅ 发布包创建完成"
    echo
    echo "📦 生成的发布包:"
    ls -lh superbizagent-*.{zip,tar.gz} 2>/dev/null || true
}

# 执行打包流程
echo "开始打包流程..."
echo "==============="

build_backend
prepare_frontend
prepare_configs
prepare_docker
create_scripts
create_archive

echo
echo "🎉 打包完成!"
echo "============"
echo "发布包位置: ${BUILD_DIR}"
echo "版本: ${VERSION}"