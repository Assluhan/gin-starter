package database

import (
	"fmt"
	"time"

	"github.com/gin-starter/gin-starter/internal/config"
	"github.com/gin-starter/gin-starter/pkg/logger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	// DefaultDB 默认数据库连接
	DefaultDB *gorm.DB
	// Sources 多数据源连接
	Sources = make(map[string]*gorm.DB)
)

// InitDatabase 初始化数据库连接
func InitDatabase(cfg *config.Config) error {
	// 检查是否启用数据库功能
	if !cfg.Database.Enabled {
		logger.Info("数据库功能已禁用，跳过初始化")
		return nil
	}

	var err error

	// 初始化默认数据库
	DefaultDB, err = initDBConnection(&cfg.Database.Default)
	if err != nil {
		return fmt.Errorf("初始化默认数据库失败: %w", err)
	}

	// 初始化多数据源
	for name, sourceCfg := range cfg.Database.Sources {
		db, err := initDBConnection(&sourceCfg)
		if err != nil {
			logger.Errorf("初始化数据源 %s 失败: %w", name, err)
			continue
		}
		Sources[name] = db
		logger.Infof("数据源 %s 初始化成功", name)
	}

	return nil
}

// initDBConnection 初始化单个数据库连接
func initDBConnection(cfg *config.DatabaseSourceConfig) (*gorm.DB, error) {
	dsn := cfg.GetDSN()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
		Logger: NewGormLogger(cfg.LogLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	// 获取底层sql.DB
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取sql.DB失败: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	// 测试连接
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("数据库连接测试失败: %w", err)
	}

	logger.Infof("数据库连接成功: %s:%d/%s", cfg.Host, cfg.Port, cfg.Database)
	return db, nil
}

// GetDB 获取默认数据库连接
func GetDB() *gorm.DB {
	return DefaultDB
}

// GetSource 获取指定数据源连接
func GetSource(name string) *gorm.DB {
	if db, exists := Sources[name]; exists {
		return db
	}
	return DefaultDB
}

// Close 关闭所有数据库连接
func Close() error {
	var errs []error

	// 关闭默认数据库
	if DefaultDB != nil {
		if sqlDB, err := DefaultDB.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errs = append(errs, fmt.Errorf("关闭默认数据库失败: %w", err))
			}
		}
	}

	// 关闭多数据源
	for name, db := range Sources {
		if sqlDB, err := db.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errs = append(errs, fmt.Errorf("关闭数据源 %s 失败: %w", name, err))
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("关闭数据库连接时发生错误: %v", errs)
	}

	return nil
}

// AutoMigrate 自动迁移数据库表结构
func AutoMigrate(models ...interface{}) error {
	if DefaultDB == nil {
		return fmt.Errorf("数据库未初始化")
	}

	return DefaultDB.AutoMigrate(models...)
}

// Transaction 执行数据库事务
func Transaction(fc func(tx *gorm.DB) error) error {
	if DefaultDB == nil {
		return fmt.Errorf("数据库未初始化")
	}

	return DefaultDB.Transaction(fc)
}
