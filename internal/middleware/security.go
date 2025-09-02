package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gin-starter/gin-starter/internal/config"
	"github.com/gin-starter/gin-starter/pkg/logger"
	"golang.org/x/time/rate"
)

// SecurityMiddleware 安全中间件
type SecurityMiddleware struct {
	config *config.Config
	limiter *rate.Limiter
}

// NewSecurityMiddleware 创建安全中间件
func NewSecurityMiddleware(cfg *config.Config) *SecurityMiddleware {
	limiter := rate.NewLimiter(rate.Every(time.Minute/time.Duration(cfg.Security.RateLimit.RequestsPerMinute)), cfg.Security.RateLimit.RequestsPerMinute)
	
	return &SecurityMiddleware{
		config:  cfg,
		limiter: limiter,
	}
}

// CORS CORS中间件
func (sm *SecurityMiddleware) CORS() gin.HandlerFunc {
	if !sm.config.Security.CORS.Enabled {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	config := cors.Config{
		AllowOrigins:     sm.config.Security.CORS.AllowedOrigins,
		AllowMethods:     sm.config.Security.CORS.AllowedMethods,
		AllowHeaders:     sm.config.Security.CORS.AllowedHeaders,
		AllowCredentials: sm.config.Security.CORS.AllowCredentials,
		MaxAge:           12 * time.Hour,
	}

	return cors.New(config)
}

// RateLimit 限流中间件
func (sm *SecurityMiddleware) RateLimit() gin.HandlerFunc {
	if !sm.config.Security.RateLimit.Enabled {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	return func(c *gin.Context) {
		if !sm.limiter.Allow() {
			logger.Warnf("请求被限流: %s", c.ClientIP())
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": "请求过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// XSS XSS防护中间件
func (sm *SecurityMiddleware) XSS() gin.HandlerFunc {
	if !sm.config.Security.XSS.Enabled {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	return func(c *gin.Context) {
		// 设置安全头
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'self'")

		// 清理请求参数中的XSS内容
		sm.cleanXSS(c)

		c.Next()
	}
}

// cleanXSS 清理XSS内容
func (sm *SecurityMiddleware) cleanXSS(c *gin.Context) {
	// 清理查询参数
	for key, values := range c.Request.URL.Query() {
		for i, value := range values {
			values[i] = sm.sanitizeInput(value)
		}
		c.Request.URL.Query()[key] = values
	}

	// 清理POST表单数据
	if c.Request.Method == "POST" {
		if err := c.Request.ParseForm(); err == nil {
			for key, values := range c.Request.PostForm {
				for i, value := range values {
					values[i] = sm.sanitizeInput(value)
				}
				c.Request.PostForm[key] = values
			}
		}
	}
}

// sanitizeInput 清理输入内容
func (sm *SecurityMiddleware) sanitizeInput(input string) string {
	// 基本的XSS防护
	dangerous := []string{
		"<script", "</script>", "javascript:", "vbscript:", "onload=", "onerror=",
		"onclick=", "onmouseover=", "onfocus=", "onblur=", "onchange=",
		"<iframe", "</iframe>", "<object", "</object>", "<embed", "</embed>",
		"<form", "</form>", "<input", "<textarea", "<select", "<option",
	}

	result := input
	for _, danger := range dangerous {
		result = strings.ReplaceAll(result, danger, "")
	}

	return result
}

// SecurityHeaders 安全头中间件
func (sm *SecurityMiddleware) SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置安全头
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		
		// 如果使用HTTPS，设置HSTS
		if c.Request.TLS != nil {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		c.Next()
	}
}

// RequestID 请求ID中间件
func (sm *SecurityMiddleware) RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = sm.generateRequestID()
		}
		
		c.Header("X-Request-ID", requestID)
		c.Set("request_id", requestID)
		
		c.Next()
	}
}

// generateRequestID 生成请求ID
func (sm *SecurityMiddleware) generateRequestID() string {
	return time.Now().Format("20060102150405") + "-" + sm.randomString(8)
}

// randomString 生成随机字符串
func (sm *SecurityMiddleware) randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}

// Timeout 超时中间件
func (sm *SecurityMiddleware) Timeout(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置超时上下文
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()
		
		c.Request = c.Request.WithContext(ctx)
		
		// 创建完成通道
		done := make(chan bool, 1)
		
		go func() {
			c.Next()
			done <- true
		}()
		
		select {
		case <-done:
			// 请求正常完成
		case <-ctx.Done():
			// 请求超时
			logger.Warnf("请求超时: %s", c.Request.URL.Path)
			c.JSON(http.StatusRequestTimeout, gin.H{
				"code":    408,
				"message": "请求超时",
			})
			c.Abort()
		}
	}
}

// Recovery 恢复中间件
func (sm *SecurityMiddleware) Recovery() gin.HandlerFunc {
	return gin.RecoveryWithWriter(gin.DefaultWriter)
}

// Logger 日志中间件
func (sm *SecurityMiddleware) Logger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	})
}
