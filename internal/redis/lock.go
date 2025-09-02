package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-starter/gin-starter/internal/config"
	"github.com/gin-starter/gin-starter/pkg/logger"
)

// DistributedLock 分布式锁接口
type DistributedLock interface {
	TryLock() (bool, error)
	Lock() error
	Unlock() error
	ForceUnlock() error
	IsLocked() (bool, error)
	IsHeldByCurrentThread() (bool, error)
}

// LockManager 锁管理器
type LockManager struct {
	client *redisson.Client
	config *config.RedissonConfig
}

// NewLockManager 创建锁管理器
func NewLockManager(cfg *config.RedissonConfig) (*LockManager, error) {
	if !cfg.Enabled {
		return nil, fmt.Errorf("Redisson未启用")
	}

	if RedissonClient == nil {
		return nil, fmt.Errorf("Redisson客户端未初始化")
	}

	return &LockManager{
		client: RedissonClient,
		config: cfg,
	}, nil
}

// GetLock 获取分布式锁
func (lm *LockManager) GetLock(name string) DistributedLock {
	return lm.client.NewRLock(name)
}

// TryLock 尝试获取锁
func (lm *LockManager) TryLock(name string) (bool, error) {
	lock := lm.GetLock(name)
	return lock.TryLock()
}

// TryLockWithTimeout 尝试获取锁（带超时）
func (lm *LockManager) TryLockWithTimeout(name string, waitTime, leaseTime time.Duration) (bool, error) {
	lock := lm.GetLock(name)
	return lock.TryLock(waitTime, leaseTime, nil)
}

// Lock 获取锁（阻塞）
func (lm *LockManager) Lock(name string) error {
	lock := lm.GetLock(name)
	return lock.Lock()
}

// LockWithTimeout 获取锁（带超时）
func (lm *LockManager) LockWithTimeout(name string, leaseTime time.Duration) error {
	lock := lm.GetLock(name)
	return lock.Lock(leaseTime, nil)
}

// Unlock 释放锁
func (lm *LockManager) Unlock(name string) error {
	lock := lm.GetLock(name)
	return lock.Unlock()
}

// ForceUnlock 强制释放锁
func (lm *LockManager) ForceUnlock(name string) error {
	lock := lm.GetLock(name)
	return lock.ForceUnlock()
}

// IsLocked 检查锁是否被持有
func (lm *LockManager) IsLocked(name string) (bool, error) {
	lock := lm.GetLock(name)
	return lock.IsLocked()
}

// IsHeldByCurrentThread 检查锁是否被当前线程持有
func (lm *LockManager) IsHeldByCurrentThread(name string) (bool, error) {
	lock := lm.GetLock(name)
	return lock.IsHeldByCurrentThread()
}

// WithLock 使用锁执行函数
func (lm *LockManager) WithLock(name string, fn func() error) error {
	lock := lm.GetLock(name)
	
	// 尝试获取锁
	acquired, err := lock.TryLock()
	if err != nil {
		return fmt.Errorf("尝试获取锁失败: %w", err)
	}
	
	if !acquired {
		return fmt.Errorf("获取锁失败: %s", name)
	}
	
	// 确保释放锁
	defer func() {
		if err := lock.Unlock(); err != nil {
			logger.Errorf("释放锁失败: %s, 错误: %v", name, err)
		}
	}()
	
	// 执行函数
	return fn()
}

// WithLockTimeout 使用锁执行函数（带超时）
func (lm *LockManager) WithLockTimeout(name string, waitTime, leaseTime time.Duration, fn func() error) error {
	lock := lm.GetLock(name)
	
	// 尝试获取锁
	acquired, err := lock.TryLock(waitTime, leaseTime, nil)
	if err != nil {
		return fmt.Errorf("尝试获取锁失败: %w", err)
	}
	
	if !acquired {
		return fmt.Errorf("获取锁失败: %s", name)
	}
	
	// 确保释放锁
	defer func() {
		if err := lock.Unlock(); err != nil {
			logger.Errorf("释放锁失败: %s, 错误: %v", name, err)
		}
	}()
	
	// 执行函数
	return fn()
}

// GetDefaultLockManager 获取默认锁管理器
func GetDefaultLockManager(cfg *config.RedissonConfig) (*LockManager, error) {
	return NewLockManager(cfg)
}

// 全局锁管理器实例
var defaultLockManager *LockManager

// InitLockManager 初始化锁管理器
func InitLockManager(cfg *config.RedissonConfig) error {
	var err error
	defaultLockManager, err = NewLockManager(cfg)
	return err
}

// GetLockManager 获取锁管理器
func GetLockManager() *LockManager {
	return defaultLockManager
}
