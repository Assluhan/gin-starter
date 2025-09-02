#!/bin/bash

# Gin Starter 快速启动脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_message() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}"
}

# 检查Go是否安装
check_go() {
    if ! command -v go &> /dev/null; then
        print_message $RED "错误: Go未安装，请先安装Go 1.21或更高版本"
        exit 1
    fi
    
    local go_version=$(go version | awk '{print $3}' | sed 's/go//')
    local major=$(echo $go_version | cut -d. -f1)
    local minor=$(echo $go_version | cut -d. -f2)
    
    if [ "$major" -lt 1 ] || ([ "$major" -eq 1 ] && [ "$minor" -lt 21 ]); then
        print_message $RED "错误: Go版本过低，需要Go 1.21或更高版本，当前版本: $go_version"
        exit 1
    fi
    
    print_message $GREEN "✓ Go版本检查通过: $go_version"
}

# 检查配置文件
check_config() {
    if [ ! -f "config/config.yaml" ]; then
        print_message $YELLOW "配置文件不存在，正在创建配置文件模板..."
        if [ -f "config/config.yaml.example" ]; then
            cp config/config.yaml.example config/config.yaml
            print_message $YELLOW "请编辑 config/config.yaml 文件，配置数据库等信息"
            print_message $YELLOW "然后重新运行此脚本"
            exit 1
        else
            print_message $RED "配置文件模板不存在，请手动创建 config/config.yaml"
            exit 1
        fi
    fi
    
    print_message $GREEN "✓ 配置文件检查通过"
}

# 创建必要目录
create_directories() {
    print_message $BLUE "创建必要的目录..."
    mkdir -p logs uploads exports static templates/report
    print_message $GREEN "✓ 目录创建完成"
}

# 下载依赖
download_deps() {
    print_message $BLUE "下载Go依赖..."
    go mod download
    go mod tidy
    print_message $GREEN "✓ 依赖下载完成"
}

# 构建项目
build_project() {
    print_message $BLUE "构建项目..."
    mkdir -p bin
    go build -o bin/server ./cmd/server
    print_message $GREEN "✓ 项目构建完成"
}

# 启动服务
start_service() {
    print_message $BLUE "启动服务..."
    
    if [ -f "bin/server" ]; then
        print_message $GREEN "使用预构建的二进制文件启动"
        ./bin/server
    else
        print_message $BLUE "直接运行Go代码"
        go run ./cmd/server
    fi
}

# 主函数
main() {
    print_message $BLUE "=== Gin Starter 快速启动脚本 ==="
    
    # 检查Go环境
    check_go
    
    # 检查配置文件
    check_config
    
    # 创建目录
    create_directories
    
    # 下载依赖
    download_deps
    
    # 询问是否构建
    read -p "是否构建项目？(y/n): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        build_project
    fi
    
    # 询问是否启动服务
    read -p "是否启动服务？(y/n): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        start_service
    else
        print_message $GREEN "启动脚本执行完成，您可以手动运行以下命令启动服务："
        print_message $YELLOW "  go run ./cmd/server"
        print_message $YELLOW "  或者"
        print_message $YELLOW "  ./bin/server"
    fi
}

# 运行主函数
main "$@"
