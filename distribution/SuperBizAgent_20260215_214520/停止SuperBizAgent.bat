@echo off
title 停止SuperBizAgent服务

echo.
echo ========================================
echo   停止SuperBizAgent所有服务
echo ========================================
echo.

echo 🛑 停止主服务...
taskkill /f /im superbizagent.exe 2>nul
if %errorlevel% equ 0 (
    echo ✅ 主服务已停止
) else (
    echo ℹ️  主服务未运行
)

echo 🛑 停止基础设施服务...
docker-compose down
if %errorlevel% equ 0 (
    echo ✅ 基础设施服务已停止
) else (
    echo ℹ️  基础设施服务未运行
)

echo 🛑 停止PDF转换服务...
cd marker-service
docker-compose down
cd ..
if %errorlevel% equ 0 (
    echo ✅ PDF转换服务已停止
) else (
    echo ℹ️  PDF转换服务未运行
)

echo.
echo ✅ 所有服务已停止
echo.
pause
