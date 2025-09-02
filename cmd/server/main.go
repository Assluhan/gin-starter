package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-starter/gin-starter/internal/auth"
	"github.com/gin-starter/gin-starter/internal/config"
	"github.com/gin-starter/gin-starter/internal/database"
	"github.com/gin-starter/gin-starter/internal/middleware"
	"github.com/gin-starter/gin-starter/internal/queue"
	"github.com/gin-starter/gin-starter/internal/redis"
	"github.com/gin-starter/gin-starter/pkg/logger"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		panic(fmt.Sprintf("加载配置失败: %v", err))
	}

	// 初始化日志
	logger.InitLogger(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output, &logger.FileConfig{
		Enabled:    cfg.Log.File.Enabled,
		Path:       cfg.Log.File.Path,
		MaxSize:    cfg.Log.File.MaxSize,
		MaxAge:     cfg.Log.File.MaxAge,
		MaxBackups: cfg.Log.File.MaxBackups,
		Compress:   cfg.Log.File.Compress,
	})

	logger.Info("Gin Starter 启动中...")

	// 设置Gin模式
	gin.SetMode(cfg.App.Mode)

	// 条件初始化数据库
	if cfg.Database.Enabled {
		if err := database.InitDatabase(cfg); err != nil {
			logger.Fatalf("初始化数据库失败: %v", err)
		}
		defer database.Close()
		logger.Info("数据库功能已启用")
	} else {
		logger.Info("数据库功能已禁用")
	}

	// 条件初始化Redis
	if cfg.Redis.Enabled {
		if err := redis.InitRedis(cfg); err != nil {
			logger.Fatalf("初始化Redis失败: %v", err)
		}
		defer redis.Close()
		logger.Info("Redis功能已启用")

		// 初始化Redisson分布式锁
		if cfg.Redisson.Enabled {
			if err := redis.InitLockManager(&cfg.Redisson); err != nil {
				logger.Warnf("初始化Redisson分布式锁失败: %v", err)
			} else {
				logger.Info("Redisson分布式锁功能已启用")
			}
		}
	} else {
		logger.Info("Redis功能已禁用")
	}

	// 条件初始化RabbitMQ
	if cfg.RabbitMQ.Enabled {
		if err := queue.InitRabbitMQ(&cfg.RabbitMQ); err != nil {
			logger.Warnf("初始化RabbitMQ失败: %v", err)
		} else {
			logger.Info("RabbitMQ功能已启用")
		}
		defer queue.CloseRabbitMQ()
	} else {
		logger.Info("RabbitMQ功能已禁用")
	}

	// 初始化JWT管理器
	jwtManager, err := auth.NewJWTManager(cfg)
	if err != nil {
		logger.Fatalf("初始化JWT管理器失败: %v", err)
	}

	// 创建Gin引擎
	engine := gin.New()

	// 初始化中间件
	authMiddleware := middleware.NewAuthMiddleware(jwtManager, cfg)
	securityMiddleware := middleware.NewSecurityMiddleware(cfg)

	// 注册中间件
	engine.Use(
		securityMiddleware.Recovery(),
		securityMiddleware.Logger(),
		securityMiddleware.RequestID(),
		securityMiddleware.SecurityHeaders(),
		securityMiddleware.CORS(),
		securityMiddleware.XSS(),
		securityMiddleware.RateLimit(),
	)

	// 设置路由
	setupRoutes(engine, authMiddleware, cfg)

	// 创建HTTP服务器
	server := &http.Server{
		Addr:           fmt.Sprintf(":%d", cfg.App.Port),
		Handler:        engine,
		ReadTimeout:    time.Duration(cfg.App.ReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(cfg.App.WriteTimeout) * time.Second,
		MaxHeaderBytes: cfg.App.MaxHeaderBytes,
	}

	// 启动服务器
	go func() {
		logger.Infof("服务器启动在端口 %d", cfg.App.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("启动服务器失败: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("正在关闭服务器...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Errorf("服务器关闭失败: %v", err)
	}

	logger.Info("服务器已关闭")
}

// setupRoutes 设置路由
func setupRoutes(engine *gin.Engine, authMiddleware *middleware.AuthMiddleware, cfg *config.Config) {
	// API版本组
	v1 := engine.Group("/api/v1")
	{
		// 健康检查
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "ok",
				"message": "服务运行正常",
				"time":    time.Now().Format(time.RFC3339),
			})
		})

		// 认证相关路由
		auth := v1.Group("/auth")
		{
			auth.POST("/login", handleLogin)
			auth.POST("/register", handleRegister)
			auth.POST("/refresh", handleRefreshToken)
			auth.POST("/logout", authMiddleware.Auth(), handleLogout)
		}

		// 需要认证的路由
		protected := v1.Group("")
		protected.Use(authMiddleware.Auth())
		{
			// 用户相关
			users := protected.Group("/users")
			{
				users.GET("/profile", handleGetProfile)
				users.PUT("/profile", handleUpdateProfile)
				users.GET("/:id", handleGetUser)
			}

			// 文件管理
			files := protected.Group("/files")
			{
				files.POST("/upload", handleFileUpload)
				files.GET("/:id", handleFileDownload)
				files.DELETE("/:id", handleFileDelete)
				files.GET("", handleFileList)
			}

			// 报表相关
			reports := protected.Group("/reports")
			{
				reports.POST("/generate", handleGenerateReport)
				reports.GET("/:id", handleGetReport)
				reports.GET("", handleReportList)
			}
		}

		// 第三方登录路由
		oauth := v1.Group("/oauth")
		{
			if cfg.OAuth.GitHub.Enabled {
				oauth.GET("/github", handleGitHubOAuth)
				oauth.GET("/github/callback", handleGitHubCallback)
			}
			if cfg.OAuth.Gitee.Enabled {
				oauth.GET("/gitee", handleGiteeOAuth)
				oauth.GET("/gitee/callback", handleGiteeCallback)
			}
			if cfg.OAuth.WeChatOpen.Enabled {
				oauth.GET("/wechat", handleWeChatOAuth)
				oauth.GET("/wechat/callback", handleWeChatCallback)
			}
			if cfg.OAuth.QQ.Enabled {
				oauth.GET("/qq", handleQQOAuth)
				oauth.GET("/qq/callback", handleQQCallback)
			}
			if cfg.OAuth.DingTalk.Enabled {
				oauth.GET("/dingtalk", handleDingTalkOAuth)
				oauth.GET("/dingtalk/callback", handleDingTalkCallback)
			}
		}
	}

	// Swagger文档
	if cfg.Swagger.Enabled {
		engine.GET("/swagger/*any", handleSwagger)
	}

	// 静态文件服务
	engine.Static("/uploads", "./uploads")
	engine.Static("/static", "./static")
}

// 处理函数占位符
func handleLogin(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "登录功能待实现"})
}

func handleRegister(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "注册功能待实现"})
}

func handleRefreshToken(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "刷新令牌功能待实现"})
}

func handleLogout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "登出功能待实现"})
}

func handleGetProfile(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "获取用户资料功能待实现"})
}

func handleUpdateProfile(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "更新用户资料功能待实现"})
}

func handleGetUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "获取用户信息功能待实现"})
}

func handleFileUpload(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "文件上传功能待实现"})
}

func handleFileDownload(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "文件下载功能待实现"})
}

func handleFileDelete(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "文件删除功能待实现"})
}

func handleFileList(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "文件列表功能待实现"})
}

func handleGenerateReport(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "生成报表功能待实现"})
}

func handleGetReport(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "获取报表功能待实现"})
}

func handleReportList(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "报表列表功能待实现"})
}

func handleGitHubOAuth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "GitHub OAuth功能待实现"})
}

func handleGitHubCallback(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "GitHub OAuth回调功能待实现"})
}

func handleGiteeOAuth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Gitee OAuth功能待实现"})
}

func handleGiteeCallback(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Gitee OAuth回调功能待实现"})
}

func handleWeChatOAuth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "微信OAuth功能待实现"})
}

func handleWeChatCallback(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "微信OAuth回调功能待实现"})
}

func handleQQOAuth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "QQ OAuth功能待实现"})
}

func handleQQCallback(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "QQ OAuth回调功能待实现"})
}

func handleDingTalkOAuth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "钉钉OAuth功能待实现"})
}

func handleDingTalkCallback(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "钉钉OAuth回调功能待实现"})
}

func handleSwagger(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Swagger文档功能待实现"})
}
