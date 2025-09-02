@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

echo ========================================
echo        Gin Starter 快速启动脚本
echo ========================================
echo.

REM 检查Go是否安装
go version >nul 2>&1
if %errorlevel% neq 0 (
    echo [错误] Go未安装，请先安装Go 1.21或更高版本
    pause
    exit /b 1
)

echo [信息] Go环境检查通过
echo.

REM 检查配置文件
if not exist "config\config.yaml" (
    echo [警告] 配置文件不存在，正在创建配置文件模板...
    if exist "config\config.yaml.example" (
        copy "config\config.yaml.example" "config\config.yaml" >nul
        echo [警告] 请编辑 config\config.yaml 文件，配置数据库等信息
        echo [警告] 然后重新运行此脚本
        pause
        exit /b 1
    ) else (
        echo [错误] 配置文件模板不存在，请手动创建 config\config.yaml
        pause
        exit /b 1
    )
)

echo [信息] 配置文件检查通过
echo.

REM 创建必要目录
echo [信息] 创建必要的目录...
if not exist "logs" mkdir logs
if not exist "uploads" mkdir uploads
if not exist "exports" mkdir exports
if not exist "static" mkdir static
if not exist "templates\report" mkdir templates\report
echo [信息] 目录创建完成
echo.

REM 下载依赖
echo [信息] 下载Go依赖...
go mod download
go mod tidy
echo [信息] 依赖下载完成
echo.

REM 询问是否构建
set /p build_choice="是否构建项目？(y/n): "
if /i "%build_choice%"=="y" (
    echo [信息] 构建项目...
    if not exist "bin" mkdir bin
    go build -o bin\server.exe cmd\server\main.go
    if %errorlevel% equ 0 (
        echo [信息] 项目构建完成
    ) else (
        echo [错误] 项目构建失败
        pause
        exit /b 1
    )
    echo.
)

REM 询问是否启动服务
set /p start_choice="是否启动服务？(y/n): "
if /i "%start_choice%"=="y" (
    echo [信息] 启动服务...
    if exist "bin\server.exe" (
        echo [信息] 使用预构建的二进制文件启动
        bin\server.exe
    ) else (
        echo [信息] 直接运行Go代码
        go run cmd\server\main.go
    )
) else (
    echo [信息] 启动脚本执行完成，您可以手动运行以下命令启动服务：
    echo [提示]   go run cmd\server\main.go
    echo [提示]   或者
    echo [提示]   bin\server.exe
    echo.
    pause
)
