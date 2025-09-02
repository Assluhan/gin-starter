package main

import (
	"log"

	"github.com/gin-starter/gin-starter/internal/config"
	"github.com/gin-starter/gin-starter/internal/database"
	"github.com/gin-starter/gin-starter/internal/redis"
	"github.com/gin-starter/gin-starter/pkg/logger"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("../../config/config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化日志
	logger.InitLogger(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output, nil)
	logger.Info("开始初始化服务...")

	// 初始化数据库
	if err := database.InitDatabase(cfg); err != nil {
		logger.Fatalf("初始化数据库失败: %v", err)
	}
	defer database.Close()
	logger.Info("数据库初始化成功")

	// 初始化Redis
	if err := redis.InitRedis(cfg); err != nil {
		logger.Fatalf("初始化Redis失败: %v", err)
	}
	defer redis.Close()
	logger.Info("Redis初始化成功")

	// 初始化Redisson分布式锁
	if err := redis.InitLockManager(&cfg.Redisson); err != nil {
		logger.Warnf("初始化Redisson分布式锁失败: %v", err)
	} else {
		logger.Info("Redisson分布式锁初始化成功")
	}

	// 这里可以添加你的业务逻辑
	logger.Info("服务初始化完成，可以开始处理业务逻辑")

	// 保持程序运行
	select {}
}
