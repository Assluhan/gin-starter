# Gin Starter - 功能完整的Gin Web启动器

一个功能完整的Gin Web框架启动器，集成了常用的企业级功能，开箱即用。

## 🚀 特性

- **Web框架**: 基于Gin的高性能HTTP框架
- **数据库**: MySQL + GORM，支持多数据源，可配置启用/禁用
- **缓存**: Redis + Redisson分布式锁，可配置启用/禁用
- **消息队列**: RabbitMQ支持
- **认证**: JWT认证，支持国密SM2算法
- **安全**: XSS防护、CORS、限流、安全头等
- **第三方登录**: GitHub、Gitee、微信、QQ、钉钉
- **文件存储**: 支持阿里云OSS、MinIO、本地存储
- **报表**: Excel、PDF报表生成
- **文档**: Swagger API文档
- **配置**: YAML配置文件管理
- **日志**: 结构化日志记录
- **数据库管理**: 内置MySQL、Redis等服务的启停管理

## 📦 安装

```bash
go get github.com/gin-starter/gin-starter
```

## 🏃‍♂️ 快速开始

### 1. 创建项目

```bash
mkdir my-project
cd my-project
go mod init my-project
go get github.com/gin-starter/gin-starter
```

### 2. 创建配置文件

创建 `config/config.yaml` 文件：

```yaml
app:
  name: "my-app"
  port: 8080
  mode: "debug"

database:
  enabled: true  # 是否启用数据库功能
  default:
    driver: "mysql"
    host: "localhost"
    port: 3306
    username: "root"
    password: "password"
    database: "my_app"

redis:
  enabled: true  # 是否启用Redis功能
  host: "localhost"
  port: 6379
  password: ""
  db: 0

jwt:
  enabled: true
  secret: "your-secret-key"
  algorithm: "sm2"
```

### 3. 启动数据库服务

#### 使用内置脚本（推荐）

```bash
# Linux/Mac
./scripts/db.sh start all

# Windows
scripts\db.bat start all
```

#### 使用Makefile

```bash
# 启动所有数据库服务
make db-start

# 查看服务状态
make db-status

# 停止所有服务
make db-stop
```

#### 使用Docker Compose

```bash
# 启动所有服务
make compose-up

# 查看服务状态
make compose-status

# 停止所有服务
make compose-down
```

### 4. 创建主程序

创建 `main.go` 文件：

```go
package main

import (
    "github.com/gin-starter/gin-starter/internal/config"
    "github.com/gin-starter/gin-starter/internal/database"
    "github.com/gin-starter/gin-starter/internal/redis"
    "github.com/gin-starter/gin-starter/pkg/logger"
)

func main() {
    // 加载配置
    cfg, err := config.LoadConfig("config/config.yaml")
    if err != nil {
        panic(err)
    }

    // 初始化日志
    logger.InitLogger(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output, nil)

    // 条件初始化数据库
    if cfg.Database.Enabled {
        if err := database.InitDatabase(cfg); err != nil {
            panic(err)
        }
    }

    // 条件初始化Redis
    if cfg.Redis.Enabled {
        if err := redis.InitRedis(cfg); err != nil {
            panic(err)
        }
    }

    // 启动服务器
    // ... 你的业务逻辑
}
```

### 5. 运行项目

```bash
go run main.go
```

## ⚙️ 配置说明

### 应用配置

```yaml
app:
  name: "应用名称"
  version: "版本号"
  port: 8080                    # 服务端口
  mode: "debug"                 # 运行模式: debug, release, test
  read_timeout: 30              # 读取超时(秒)
  write_timeout: 30             # 写入超时(秒)
  max_header_bytes: 1048576     # 最大请求头大小
```

### 数据库配置

```yaml
database:
  enabled: true                 # 是否启用数据库功能
  default:
    driver: "mysql"             # 数据库驱动
    host: "localhost"           # 数据库主机
    port: 3306                  # 数据库端口
    username: "root"            # 用户名
    password: "password"        # 密码
    database: "db_name"         # 数据库名
    charset: "utf8mb4"          # 字符集
    max_idle_conns: 10          # 最大空闲连接数
    max_open_conns: 100         # 最大打开连接数
    conn_max_lifetime: 3600     # 连接最大生命周期(秒)
    log_level: "info"           # 日志级别

  # 多数据源配置
  sources:
    master:
      # 主库配置...
    slave:
      # 从库配置...
```

### Redis配置

```yaml
redis:
  enabled: true                 # 是否启用Redis功能
  host: "localhost"             # Redis主机
  port: 6379                    # Redis端口
  password: ""                  # Redis密码
  db: 0                         # 数据库编号
  pool_size: 10                 # 连接池大小
  min_idle_conns: 5             # 最小空闲连接数
  dial_timeout: 5               # 连接超时(秒)
  read_timeout: 3               # 读取超时(秒)
  write_timeout: 3              # 写入超时(秒)

redisson:
  enabled: true                 # 是否启用Redisson
  lock_timeout: 30000           # 锁超时时间(毫秒)
  wait_timeout: 10000           # 等待超时时间(毫秒)
  retry_interval: 1000          # 重试间隔(毫秒)
```

## 🗄️ 数据库管理

### 内置脚本管理

项目提供了完整的数据库服务管理脚本，支持MySQL、Redis、RabbitMQ、MinIO等服务的启停管理。

#### Linux/Mac 使用

```bash
# 启动所有服务
./scripts/db.sh start all

# 启动特定服务
./scripts/db.sh start mysql
./scripts/db.sh start redis

# 停止服务
./scripts/db.sh stop all
./scripts/db.sh stop mysql

# 重启服务
./scripts/db.sh restart all

# 查看服务状态
./scripts/db.sh status

# 查看服务日志
./scripts/db.sh logs
./scripts/db.sh logs mysql

# 清理所有容器和数据
./scripts/db.sh clean
```

#### Windows 使用

```batch
# 启动所有服务
scripts\db.bat start all

# 启动特定服务
scripts\db.bat start mysql
scripts\db.bat start redis

# 停止服务
scripts\db.bat stop all

# 查看服务状态
scripts\db.bat status
```

### Makefile 管理

```bash
# 启动数据库服务
make db-start

# 停止数据库服务
make db-stop

# 重启数据库服务
make db-restart

# 查看服务状态
make db-status

# 查看服务日志
make db-logs

# 清理服务
make db-clean
```

### Docker Compose 管理

```bash
# 启动所有服务
make compose-up

# 停止所有服务
make compose-down

# 重启所有服务
make compose-restart

# 查看服务状态
make compose-status

# 查看服务日志
make compose-logs
```

### 服务端口

| 服务 | 端口 | 说明 |
|------|------|------|
| MySQL | 3306 | 数据库服务 |
| Redis | 6379 | 缓存服务 |
| RabbitMQ | 5672 | 消息队列服务 |
| RabbitMQ管理界面 | 15672 | Web管理界面 (guest/guest) |
| MinIO | 9000 | 对象存储服务 |
| MinIO控制台 | 9001 | Web控制台 (minioadmin/minioadmin) |

## 🔧 使用示例

### 数据库操作

```go
import "github.com/gin-starter/gin-starter/internal/database"

// 获取默认数据库连接
db := database.GetDB()

// 获取指定数据源
masterDB := database.GetSource("master")

// 自动迁移
err := database.AutoMigrate(&User{}, &Order{})

// 事务操作
err := database.Transaction(func(tx *gorm.DB) error {
    // 在事务中执行操作
    return nil
})
```

### Redis操作

```go
import "github.com/gin-starter/gin-starter/internal/redis"

// 设置值
err := redis.Set(ctx, "key", "value", time.Hour)

// 获取值
value, err := redis.Get(ctx, "key")

// 删除键
err := redis.Del(ctx, "key1", "key2")

// 检查键是否存在
exists, err := redis.Exists(ctx, "key")
```

### 分布式锁

```go
import "github.com/gin-starter/gin-starter/internal/redis"

// 获取锁管理器
lockManager := redis.GetLockManager()

// 使用锁执行函数
err := lockManager.WithLock("lock_name", func() error {
    // 临界区代码
    return nil
})

// 带超时的锁
err := lockManager.WithLockTimeout("lock_name", 5*time.Second, 30*time.Second, func() error {
    // 临界区代码
    return nil
})
```

### JWT认证

```go
import "github.com/gin-starter/gin-starter/internal/auth"

// 创建JWT管理器
jwtManager, err := auth.NewJWTManager(cfg)

// 生成令牌
token, err := jwtManager.GenerateToken(userID, username, email, role)

// 验证令牌
claims, err := jwtManager.ValidateToken(token)

// 刷新令牌
newToken, err := jwtManager.RefreshToken(refreshToken)
```

### 中间件使用

```go
import "github.com/gin-starter/gin-starter/internal/middleware"

// 创建认证中间件
authMiddleware := middleware.NewAuthMiddleware(jwtManager, cfg)

// 创建安全中间件
securityMiddleware := middleware.NewSecurityMiddleware(cfg)

// 使用中间件
engine.Use(
    securityMiddleware.Recovery(),
    securityMiddleware.Logger(),
    securityMiddleware.CORS(),
    securityMiddleware.XSS(),
    securityMiddleware.RateLimit(),
)

// 需要认证的路由
protected := engine.Group("/api")
protected.Use(authMiddleware.Auth())

// 需要特定角色的路由
admin := protected.Group("/admin")
admin.Use(authMiddleware.RequireRole("admin"))
```

## 📚 API文档

启动服务后，访问 `http://localhost:8080/swagger/index.html` 查看API文档。

## 🗂️ 项目结构

```
gin-starter/
├── cmd/                    # 命令行工具
│   └── server/            # 服务器入口
├── config/                 # 配置文件
├── internal/               # 内部包
│   ├── auth/              # 认证相关
│   ├── config/            # 配置结构
│   ├── database/          # 数据库相关
│   ├── middleware/        # 中间件
│   ├── models/            # 数据模型
│   ├── oauth/             # 第三方登录
│   ├── oss/               # 对象存储
│   ├── queue/             # 消息队列
│   ├── redis/             # Redis相关
│   ├── report/            # 报表功能
│   └── swagger/           # Swagger文档
├── pkg/                   # 公共包
│   ├── logger/            # 日志包
│   └── utils/             # 工具包
├── scripts/                # 管理脚本
│   ├── db.sh              # 数据库管理脚本(Linux/Mac)
│   ├── db.bat             # 数据库管理脚本(Windows)
│   ├── start.sh           # 启动脚本(Linux/Mac)
│   └── start.bat          # 启动脚本(Windows)
├── docker/                 # Docker配置
├── docs/                   # 文档
├── examples/               # 示例代码
├── go.mod                  # Go模块文件
├── Makefile                # 构建脚本
├── Dockerfile              # 容器化
├── docker-compose.yml      # 本地开发环境
└── README.md               # 说明文档
```

## 🚀 部署

### Docker部署

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
COPY --from=builder /app/config ./config

EXPOSE 8080
CMD ["./main"]
```

### 构建

```bash
# 构建二进制文件
go build -o bin/server ./cmd/server

# 交叉编译
GOOS=linux GOARCH=amd64 go build -o bin/server-linux ./cmd/server
GOOS=windows GOARCH=amd64 go build -o bin/server-windows.exe ./cmd/server
```

## 🤝 贡献

欢迎提交Issue和Pull Request！

## 📄 许可证

MIT License

## 🔗 相关链接

- [Gin框架](https://github.com/gin-gonic/gin)
- [GORM](https://gorm.io/)
- [Redis](https://redis.io/)
- [RabbitMQ](https://www.rabbitmq.com/)
- [Swagger](https://swagger.io/)

## 📞 联系方式

如有问题，请提交Issue或联系维护者。
