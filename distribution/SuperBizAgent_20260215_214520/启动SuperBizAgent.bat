@echo off
chcp 65001 >nul
title SuperBizAgent 智能助手

echo.
echo ╔══════════════════════════════════════════════════════════════╗
echo ║                    SuperBizAgent 智能助手                    ║
echo ║                        一键启动程序                          ║
echo ╚══════════════════════════════════════════════════════════════╝
echo.

:: 检查管理员权限
net session >nul 2>&1
if %errorLevel% == 0 (
    echo ⚠️  检测到管理员权限，这可能会导致问题
    echo    建议以普通用户身份运行此程序
    echo.
)

:: 检查Docker
echo 🔍 检查Docker环境...
docker --version >nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ 错误: 未检测到Docker
    echo    请先安装Docker Desktop: https://www.docker.com/products/docker-desktop
    echo.
    pause
    exit /b 1
)

docker info >nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ 错误: Docker未运行
    echo    请先启动Docker Desktop
    echo.
    pause
    exit /b 1
)

echo ✅ Docker环境正常
echo.

:: 检查端口占用
echo 🔍 检查端口占用情况...
echo 端口 6872 (主服务): 
netstat -an | findstr :6872 | findstr LISTENING >nul
if %errorlevel% equ 0 (
    echo    ⚠️  端口6872已被占用
) else (
    echo    ✅ 端口6872可用
)

echo 端口 19530 (Milvus): 
netstat -an | findstr :19530 | findstr LISTENING >nul
if %errorlevel% equ 0 (
    echo    ⚠️  端口19530已被占用
) else (
    echo    ✅ 端口19530可用
)

echo 端口 8000 (Attu): 
netstat -an | findstr :8000 | findstr LISTENING >nul
if %errorlevel% equ 0 (
    echo    ⚠️  端口8000已被占用
) else (
    echo    ✅ 端口8000可用
)

echo 端口 8002 (PDF转换): 
netstat -an | findstr :8002 | findstr LISTENING >nul
if %errorlevel% equ 0 (
    echo    ⚠️  端口8002已被占用
) else (
    echo    ✅ 端口8002可用
)
echo.

:: 启动基础设施服务
echo 🚀 启动基础设施服务...
docker-compose up -d
if %errorlevel% neq 0 (
    echo ❌ 基础设施启动失败
    echo    请检查Docker配置和网络连接
    echo.
    pause
    exit /b 1
)

echo ✅ 基础设施服务启动完成
echo.

:: 等待服务就绪
echo ⏳ 等待服务初始化 (约60秒)...
timeout /t 60 /nobreak >nul

:: 启动Marker服务
echo 🚀 启动PDF转换服务...
cd marker-service
docker-compose up -d
if %errorlevel% neq 0 (
    echo ❌ PDF转换服务启动失败
    echo    继续启动主服务...
) else (
    echo ✅ PDF转换服务启动完成
)
cd ..

:: 等待Marker服务
timeout /t 30 /nobreak >nul

:: 启动主服务
echo 🚀 启动SuperBizAgent主服务...
echo.
echo ========================================
echo   SuperBizAgent 正在启动...
echo ========================================
echo 访问地址:
echo   🌐 前端界面: http://localhost:6872
echo   🗄️  Milvus管理: http://localhost:8000  
echo   📄 PDF转换: http://localhost:8002
echo   📊 Milvus数据库: localhost:19530
echo ========================================
echo.
echo 按 Ctrl+C 可以停止所有服务
echo.

start "" "superbizagent.exe"

echo.
echo ✅ SuperBizAgent 启动完成!
echo.
echo 提示: 最小化此窗口可以让程序在后台继续运行
echo       要完全停止服务，请运行"停止SuperBizAgent.bat"
echo.

:: 保持窗口开启
:loop
timeout /t 30 /nobreak >nul
goto loop
