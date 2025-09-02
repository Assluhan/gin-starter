#!/bin/bash

# Gin Starter 数据库和Redis管理脚本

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

# 检查Docker是否安装
check_docker() {
    if ! command -v docker &> /dev/null; then
        print_message $RED "错误: Docker未安装，请先安装Docker"
        exit 1
    fi
    
    if ! docker info &> /dev/null; then
        print_message $RED "错误: Docker服务未运行，请启动Docker服务"
        exit 1
    fi
    
    print_message $GREEN "✓ Docker检查通过"
}

# 检查Docker Compose是否安装
check_docker_compose() {
    if ! command -v docker-compose &> /dev/null; then
        print_message $RED "错误: Docker Compose未安装，请先安装Docker Compose"
        exit 1
    fi
    
    print_message $GREEN "✓ Docker Compose检查通过"
}

# 启动MySQL
start_mysql() {
    print_message $BLUE "启动MySQL..."
    
    if docker ps -q -f name=gin-starter-mysql | grep -q .; then
        print_message $YELLOW "MySQL容器已在运行"
        return
    fi
    
    if docker ps -aq -f name=gin-starter-mysql | grep -q .; then
        print_message $BLUE "启动已存在的MySQL容器..."
        docker start gin-starter-mysql
    else
        print_message $BLUE "创建并启动MySQL容器..."
        docker run -d \
            --name gin-starter-mysql \
            --network gin-starter-network \
            -e MYSQL_ROOT_PASSWORD=password \
            -e MYSQL_DATABASE=gin_starter \
            -e MYSQL_USER=gin_user \
            -e MYSQL_PASSWORD=gin_pass \
            -p 3306:3306 \
            -v mysql_data:/var/lib/mysql \
            -v $(pwd)/docker/mysql/init.sql:/docker-entrypoint-initdb.d/init.sql \
            mysql:8.0 \
            --default-authentication-plugin=mysql_native_password
    fi
    
    # 等待MySQL启动
    print_message $BLUE "等待MySQL启动..."
    sleep 10
    
    # 测试连接
    if docker exec gin-starter-mysql mysqladmin ping -h localhost -u root -ppassword &> /dev/null; then
        print_message $GREEN "✓ MySQL启动成功"
    else
        print_message $RED "✗ MySQL启动失败"
        exit 1
    fi
}

# 启动Redis
start_redis() {
    print_message $BLUE "启动Redis..."
    
    if docker ps -q -f name=gin-starter-redis | grep -q .; then
        print_message $YELLOW "Redis容器已在运行"
        return
    fi
    
    if docker ps -aq -f name=gin-starter-redis | grep -q .; then
        print_message $BLUE "启动已存在的Redis容器..."
        docker start gin-starter-redis
    else
        print_message $BLUE "创建并启动Redis容器..."
        docker run -d \
            --name gin-starter-redis \
            --network gin-starter-network \
            -p 6379:6379 \
            -v redis_data:/data \
            redis:7-alpine \
            redis-server --appendonly yes
    fi
    
    # 等待Redis启动
    print_message $BLUE "等待Redis启动..."
    sleep 5
    
    # 测试连接
    if docker exec gin-starter-redis redis-cli ping &> /dev/null; then
        print_message $GREEN "✓ Redis启动成功"
    else
        print_message $RED "✗ Redis启动失败"
        exit 1
    fi
}

# 启动RabbitMQ
start_rabbitmq() {
    print_message $BLUE "启动RabbitMQ..."
    
    if docker ps -q -f name=gin-starter-rabbitmq | grep -q .; then
        print_message $YELLOW "RabbitMQ容器已在运行"
        return
    fi
    
    if docker ps -aq -f name=gin-starter-rabbitmq | grep -q .; then
        print_message $BLUE "启动已存在的RabbitMQ容器..."
        docker start gin-starter-rabbitmq
    else
        print_message $BLUE "创建并启动RabbitMQ容器..."
        docker run -d \
            --name gin-starter-rabbitmq \
            --network gin-starter-network \
            -e RABBITMQ_DEFAULT_USER=guest \
            -e RABBITMQ_DEFAULT_PASS=guest \
            -p 5672:5672 \
            -p 15672:15672 \
            -v rabbitmq_data:/var/lib/rabbitmq \
            rabbitmq:3-management-alpine
    fi
    
    # 等待RabbitMQ启动
    print_message $BLUE "等待RabbitMQ启动..."
    sleep 10
    
    print_message $GREEN "✓ RabbitMQ启动成功"
    print_message $BLUE "RabbitMQ管理界面: http://localhost:15672 (guest/guest)"
}

# 启动MinIO
start_minio() {
    print_message $BLUE "启动MinIO..."
    
    if docker ps -q -f name=gin-starter-minio | grep -q .; then
        print_message $YELLOW "MinIO容器已在运行"
        return
    fi
    
    if docker ps -aq -f name=gin-starter-minio | grep -q .; then
        print_message $BLUE "启动已存在的MinIO容器..."
        docker start gin-starter-minio
    else
        print_message $BLUE "创建并启动MinIO容器..."
        docker run -d \
            --name gin-starter-minio \
            --network gin-starter-network \
            -e MINIO_ROOT_USER=minioadmin \
            -e MINIO_ROOT_PASSWORD=minioadmin \
            -p 9000:9000 \
            -p 9001:9001 \
            -v minio_data:/data \
            minio/minio:latest \
            server /data --console-address ":9001"
    fi
    
    # 等待MinIO启动
    print_message $BLUE "等待MinIO启动..."
    sleep 10
    
    print_message $GREEN "✓ MinIO启动成功"
    print_message $BLUE "MinIO控制台: http://localhost:9001 (minioadmin/minioadmin)"
}

# 停止服务
stop_service() {
    local service_name=$1
    local container_name="gin-starter-${service_name}"
    
    if docker ps -q -f name=$container_name | grep -q .; then
        print_message $BLUE "停止${service_name}..."
        docker stop $container_name
        print_message $GREEN "✓ ${service_name}已停止"
    else
        print_message $YELLOW "${service_name}未在运行"
    fi
}

# 停止所有服务
stop_all() {
    print_message $BLUE "停止所有服务..."
    
    stop_service "mysql"
    stop_service "redis"
    stop_service "rabbitmq"
    stop_service "minio"
    
    print_message $GREEN "✓ 所有服务已停止"
}

# 启动所有服务
start_all() {
    print_message $BLUE "启动所有服务..."
    
    # 创建网络
    if ! docker network ls | grep -q gin-starter-network; then
        print_message $BLUE "创建Docker网络..."
        docker network create gin-starter-network
    fi
    
    start_mysql
    start_redis
    start_rabbitmq
    start_minio
    
    print_message $GREEN "✓ 所有服务启动完成"
}

# 重启服务
restart_service() {
    local service_name=$1
    local container_name="gin-starter-${service_name}"
    
    if docker ps -q -f name=$container_name | grep -q .; then
        print_message $BLUE "重启${service_name}..."
        docker restart $container_name
        print_message $GREEN "✓ ${service_name}已重启"
    else
        print_message $YELLOW "${service_name}未在运行，正在启动..."
        case $service_name in
            "mysql") start_mysql ;;
            "redis") start_redis ;;
            "rabbitmq") start_rabbitmq ;;
            "minio") start_minio ;;
            *) print_message $RED "未知服务: ${service_name}" ;;
        esac
    fi
}

# 重启所有服务
restart_all() {
    print_message $BLUE "重启所有服务..."
    stop_all
    sleep 2
    start_all
}

# 查看服务状态
status() {
    print_message $BLUE "服务状态:"
    echo
    
    # MySQL状态
    if docker ps -q -f name=gin-starter-mysql | grep -q .; then
        print_message $GREEN "✓ MySQL: 运行中 (端口: 3306)"
    else
        print_message $RED "✗ MySQL: 未运行"
    fi
    
    # Redis状态
    if docker ps -q -f name=gin-starter-redis | grep -q .; then
        print_message $GREEN "✓ Redis: 运行中 (端口: 6379)"
    else
        print_message $RED "✗ Redis: 未运行"
    fi
    
    # RabbitMQ状态
    if docker ps -q -f name=gin-starter-rabbitmq | grep -q .; then
        print_message $GREEN "✓ RabbitMQ: 运行中 (端口: 5672, 管理界面: 15672)"
    else
        print_message $RED "✗ RabbitMQ: 未运行"
    fi
    
    # MinIO状态
    if docker ps -q -f name=gin-starter-minio | grep -q .; then
        print_message $GREEN "✓ MinIO: 运行中 (端口: 9000, 控制台: 9001)"
    else
        print_message $RED "✗ MinIO: 未运行"
    fi
}

# 清理服务
clean() {
    print_message $YELLOW "警告: 这将删除所有容器和数据卷！"
    read -p "确定要继续吗？(y/n): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        print_message $BLUE "清理所有服务..."
        
        # 停止并删除容器
        docker stop gin-starter-mysql gin-starter-redis gin-starter-rabbitmq gin-starter-minio 2>/dev/null || true
        docker rm gin-starter-mysql gin-starter-redis gin-starter-rabbitmq gin-starter-minio 2>/dev/null || true
        
        # 删除数据卷
        docker volume rm mysql_data redis_data rabbitmq_data minio_data 2>/dev/null || true
        
        # 删除网络
        docker network rm gin-starter-network 2>/dev/null || true
        
        print_message $GREEN "✓ 清理完成"
    else
        print_message $BLUE "取消清理操作"
    fi
}

# 查看日志
logs() {
    local service_name=$1
    
    if [ -z "$service_name" ]; then
        print_message $BLUE "查看所有服务日志..."
        docker-compose logs -f
    else
        local container_name="gin-starter-${service_name}"
        if docker ps -q -f name=$container_name | grep -q .; then
            print_message $BLUE "查看${service_name}日志..."
            docker logs -f $container_name
        else
            print_message $RED "${service_name}未在运行"
        fi
    fi
}

# 显示帮助信息
show_help() {
    echo "Gin Starter 数据库和Redis管理脚本"
    echo
    echo "用法: $0 [命令] [服务名]"
    echo
    echo "命令:"
    echo "  start [服务名]    启动服务 (mysql, redis, rabbitmq, minio, all)"
    echo "  stop [服务名]     停止服务 (mysql, redis, rabbitmq, minio, all)"
    echo "  restart [服务名]  重启服务 (mysql, redis, rabbitmq, minio, all)"
    echo "  status            查看服务状态"
    echo "  logs [服务名]     查看服务日志"
    echo "  clean             清理所有容器和数据"
    echo "  help              显示此帮助信息"
    echo
    echo "示例:"
    echo "  $0 start all     启动所有服务"
    echo "  $0 start mysql   启动MySQL"
    echo "  $0 stop redis    停止Redis"
    echo "  $0 status        查看服务状态"
    echo "  $0 logs mysql    查看MySQL日志"
}

# 主函数
main() {
    # 检查Docker环境
    check_docker
    check_docker_compose
    
    case "${1:-help}" in
        "start")
            case "${2:-all}" in
                "mysql") start_mysql ;;
                "redis") start_redis ;;
                "rabbitmq") start_rabbitmq ;;
                "minio") start_minio ;;
                "all"|*) start_all ;;
            esac
            ;;
        "stop")
            case "${2:-all}" in
                "mysql") stop_service "mysql" ;;
                "redis") stop_service "redis" ;;
                "rabbitmq") stop_service "rabbitmq" ;;
                "minio") stop_service "minio" ;;
                "all"|*) stop_all ;;
            esac
            ;;
        "restart")
            case "${2:-all}" in
                "mysql") restart_service "mysql" ;;
                "redis") restart_service "redis" ;;
                "rabbitmq") restart_service "rabbitmq" ;;
                "minio") restart_service "minio" ;;
                "all"|*) restart_all ;;
            esac
            ;;
        "status")
            status
            ;;
        "logs")
            logs "$2"
            ;;
        "clean")
            clean
            ;;
        "help"|*)
            show_help
            ;;
    esac
}

# 运行主函数
main "$@"
