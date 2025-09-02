@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

echo ========================================
echo        Gin Starter 数据库管理脚本
echo ========================================
echo.

REM 检查Docker是否安装
docker version >nul 2>&1
if %errorlevel% neq 0 (
    echo [错误] Docker未安装，请先安装Docker
    pause
    exit /b 1
)

REM 检查Docker服务是否运行
docker info >nul 2>&1
if %errorlevel% neq 0 (
    echo [错误] Docker服务未运行，请启动Docker服务
    pause
    exit /b 1
)

echo [信息] Docker环境检查通过
echo.

REM 检查Docker Compose是否安装
docker-compose version >nul 2>&1
if %errorlevel% neq 0 (
    echo [错误] Docker Compose未安装，请先安装Docker Compose
    pause
    exit /b 1
)

echo [信息] Docker Compose检查通过
echo.

REM 获取命令参数
set "command=%1"
set "service=%2"

if "%command%"=="" set "command=help"

REM 启动MySQL
:start_mysql
if "%command%"=="start" if "%service%"=="mysql" goto do_start_mysql
if "%command%"=="start" if "%service%"=="all" goto do_start_mysql
goto start_redis

:do_start_mysql
echo [信息] 启动MySQL...
docker ps -q -f name=gin-starter-mysql | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [警告] MySQL容器已在运行
    goto start_redis
)

docker ps -aq -f name=gin-starter-mysql | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [信息] 启动已存在的MySQL容器...
    docker start gin-starter-mysql
) else (
    echo [信息] 创建并启动MySQL容器...
    docker run -d --name gin-starter-mysql --network gin-starter-network -e MYSQL_ROOT_PASSWORD=password -e MYSQL_DATABASE=gin_starter -e MYSQL_USER=gin_user -e MYSQL_PASSWORD=gin_pass -p 3306:3306 -v mysql_data:/var/lib/mysql -v %cd%/docker/mysql/init.sql:/docker-entrypoint-initdb.d/init.sql mysql:8.0 --default-authentication-plugin=mysql_native_password
)

echo [信息] 等待MySQL启动...
timeout /t 10 /nobreak >nul
echo [信息] MySQL启动完成
goto start_redis

REM 启动Redis
:start_redis
if "%command%"=="start" if "%service%"=="redis" goto do_start_redis
if "%command%"=="start" if "%service%"=="all" goto do_start_redis
goto start_rabbitmq

:do_start_redis
echo [信息] 启动Redis...
docker ps -q -f name=gin-starter-redis | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [警告] Redis容器已在运行
    goto start_rabbitmq
)

docker ps -aq -f name=gin-starter-redis | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [信息] 启动已存在的Redis容器...
    docker start gin-starter-redis
) else (
    echo [信息] 创建并启动Redis容器...
    docker run -d --name gin-starter-redis --network gin-starter-network -p 6379:6379 -v redis_data:/data redis:7-alpine redis-server --appendonly yes
)

echo [信息] 等待Redis启动...
timeout /t 5 /nobreak >nul
echo [信息] Redis启动完成
goto start_rabbitmq

REM 启动RabbitMQ
:start_rabbitmq
if "%command%"=="start" if "%service%"=="rabbitmq" goto do_start_rabbitmq
if "%command%"=="start" if "%service%"=="all" goto do_start_rabbitmq
goto start_minio

:do_start_rabbitmq
echo [信息] 启动RabbitMQ...
docker ps -q -f name=gin-starter-rabbitmq | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [警告] RabbitMQ容器已在运行
    goto start_minio
)

docker ps -aq -f name=gin-starter-rabbitmq | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [信息] 启动已存在的RabbitMQ容器...
    docker start gin-starter-rabbitmq
) else (
    echo [信息] 创建并启动RabbitMQ容器...
    docker run -d --name gin-starter-rabbitmq --network gin-starter-network -e RABBITMQ_DEFAULT_USER=guest -e RABBITMQ_DEFAULT_PASS=guest -p 5672:5672 -p 15672:15672 -v rabbitmq_data:/var/lib/rabbitmq rabbitmq:3-management-alpine
)

echo [信息] 等待RabbitMQ启动...
timeout /t 10 /nobreak >nul
echo [信息] RabbitMQ启动完成
echo [信息] RabbitMQ管理界面: http://localhost:15672 (guest/guest)
goto start_minio

REM 启动MinIO
:start_minio
if "%command%"=="start" if "%service%"=="minio" goto do_start_minio
if "%command%"=="start" if "%service%"=="all" goto do_start_minio
goto start_all

:do_start_minio
echo [信息] 启动MinIO...
docker ps -q -f name=gin-starter-minio | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [警告] MinIO容器已在运行
    goto start_all
)

docker ps -aq -f name=gin-starter-minio | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [信息] 启动已存在的MinIO容器...
    docker start gin-starter-minio
) else (
    echo [信息] 创建并启动MinIO容器...
    docker run -d --name gin-starter-minio --network gin-starter-network -e MINIO_ROOT_USER=minioadmin -e MINIO_ROOT_PASSWORD=minioadmin -p 9000:9000 -p 9001:9001 -v minio_data:/data minio/minio:latest server /data --console-address ":9001"
)

echo [信息] 等待MinIO启动...
timeout /t 10 /nobreak >nul
echo [信息] MinIO启动完成
echo [信息] MinIO控制台: http://localhost:9001 (minioadmin/minioadmin)
goto start_all

REM 启动所有服务
:start_all
if "%command%"=="start" if "%service%"=="" goto do_start_all
if "%command%"=="start" if "%service%"=="all" goto do_start_all
goto stop_services

:do_start_all
echo [信息] 启动所有服务...

REM 创建网络
docker network ls | findstr gin-starter-network >nul 2>&1
if %errorlevel% neq 0 (
    echo [信息] 创建Docker网络...
    docker network create gin-starter-network
)

call :start_mysql
call :start_redis
call :start_rabbitmq
call :start_minio

echo [信息] 所有服务启动完成
goto end

REM 停止服务
:stop_services
if "%command%"=="stop" goto do_stop_services
goto restart_services

:do_stop_services
if "%service%"=="mysql" (
    echo [信息] 停止MySQL...
    docker stop gin-starter-mysql 2>nul
    echo [信息] MySQL已停止
) else if "%service%"=="redis" (
    echo [信息] 停止Redis...
    docker stop gin-starter-redis 2>nul
    echo [信息] Redis已停止
) else if "%service%"=="rabbitmq" (
    echo [信息] 停止RabbitMQ...
    docker stop gin-starter-rabbitmq 2>nul
    echo [信息] RabbitMQ已停止
) else if "%service%"=="minio" (
    echo [信息] 停止MinIO...
    docker stop gin-starter-minio 2>nul
    echo [信息] MinIO已停止
) else (
    echo [信息] 停止所有服务...
    docker stop gin-starter-mysql gin-starter-redis gin-starter-rabbitmq gin-starter-minio 2>nul
    echo [信息] 所有服务已停止
)
goto end

REM 重启服务
:restart_services
if "%command%"=="restart" goto do_restart_services
goto status_check

:do_restart_services
if "%service%"=="mysql" (
    echo [信息] 重启MySQL...
    docker restart gin-starter-mysql 2>nul
    echo [信息] MySQL已重启
) else if "%service%"=="redis" (
    echo [信息] 重启Redis...
    docker restart gin-starter-redis 2>nul
    echo [信息] Redis已重启
) else if "%service%"=="rabbitmq" (
    echo [信息] 重启RabbitMQ...
    docker restart gin-starter-rabbitmq 2>nul
    echo [信息] RabbitMQ已重启
) else if "%service%"=="minio" (
    echo [信息] 重启MinIO...
    docker restart gin-starter-minio 2>nul
    echo [信息] MinIO已重启
) else (
    echo [信息] 重启所有服务...
    docker restart gin-starter-mysql gin-starter-redis gin-starter-rabbitmq gin-starter-minio 2>nul
    echo [信息] 所有服务已重启
)
goto end

REM 状态检查
:status_check
if "%command%"=="status" goto do_status_check
goto logs_check

:do_status_check
echo [信息] 服务状态:
echo.

REM MySQL状态
docker ps -q -f name=gin-starter-mysql | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [✓] MySQL: 运行中 (端口: 3306)
) else (
    echo [✗] MySQL: 未运行
)

REM Redis状态
docker ps -q -f name=gin-starter-redis | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [✓] Redis: 运行中 (端口: 6379)
) else (
    echo [✗] Redis: 未运行
)

REM RabbitMQ状态
docker ps -q -f name=gin-starter-rabbitmq | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [✓] RabbitMQ: 运行中 (端口: 5672, 管理界面: 15672)
) else (
    echo [✗] RabbitMQ: 未运行
)

REM MinIO状态
docker ps -q -f name=gin-starter-minio | findstr . >nul 2>&1
if %errorlevel% equ 0 (
    echo [✓] MinIO: 运行中 (端口: 9000, 控制台: 9001)
) else (
    echo [✗] MinIO: 未运行
)
goto end

REM 日志查看
:logs_check
if "%command%"=="logs" goto do_logs_check
goto clean_check

:do_logs_check
if "%service%"=="" (
    echo [信息] 查看所有服务日志...
    docker-compose logs -f
) else (
    echo [信息] 查看%service%日志...
    docker logs -f gin-starter-%service%
)
goto end

REM 清理服务
:clean_check
if "%command%"=="clean" goto do_clean_check
goto help_display

:do_clean_check
echo [警告] 这将删除所有容器和数据卷！
set /p clean_choice="确定要继续吗？(y/n): "
if /i "%clean_choice%"=="y" (
    echo [信息] 清理所有服务...
    
    REM 停止并删除容器
    docker stop gin-starter-mysql gin-starter-redis gin-starter-rabbitmq gin-starter-minio 2>nul
    docker rm gin-starter-mysql gin-starter-redis gin-starter-rabbitmq gin-starter-minio 2>nul
    
    REM 删除数据卷
    docker volume rm mysql_data redis_data rabbitmq_data minio_data 2>nul
    
    REM 删除网络
    docker network rm gin-starter-network 2>nul
    
    echo [信息] 清理完成
) else (
    echo [信息] 取消清理操作
)
goto end

REM 帮助信息
:help_display
echo Gin Starter 数据库管理脚本
echo.
echo 用法: %0 [命令] [服务名]
echo.
echo 命令:
echo   start [服务名]    启动服务 (mysql, redis, rabbitmq, minio, all)
echo   stop [服务名]     停止服务 (mysql, redis, rabbitmq, minio, all)
echo   restart [服务名]  重启服务 (mysql, redis, rabbitmq, minio, all)
echo   status            查看服务状态
echo   logs [服务名]     查看服务日志
echo   clean             清理所有容器和数据
echo   help              显示此帮助信息
echo.
echo 示例:
echo   %0 start all     启动所有服务
echo   %0 start mysql   启动MySQL
echo   %0 stop redis    停止Redis
echo   %0 status        查看服务状态
echo   %0 logs mysql    查看MySQL日志

:end
echo.
pause
