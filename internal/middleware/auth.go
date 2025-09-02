package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-starter/gin-starter/internal/auth"
	"github.com/gin-starter/gin-starter/internal/config"
	"github.com/gin-starter/gin-starter/pkg/logger"
)

// AuthMiddleware JWT认证中间件
type AuthMiddleware struct {
	jwtManager *auth.JWTManager
	config     *config.Config
}

// NewAuthMiddleware 创建认证中间件
func NewAuthMiddleware(jwtManager *auth.JWTManager, cfg *config.Config) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
		config:     cfg,
	}
}

// Auth 认证中间件
func (am *AuthMiddleware) Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查是否跳过认证
		if am.shouldSkipAuth(c.Request.URL.Path) {
			c.Next()
			return
		}

		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "缺少认证令牌",
			})
			c.Abort()
			return
		}

		// 检查Bearer前缀
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "无效的认证令牌格式",
			})
			c.Abort()
			return
		}

		// 提取令牌
		token := strings.TrimPrefix(authHeader, "Bearer ")

		// 验证令牌
		claims, err := am.jwtManager.ValidateToken(token)
		if err != nil {
			logger.Warnf("JWT令牌验证失败: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "无效的认证令牌",
			})
			c.Abort()
			return
		}

		// 检查令牌是否过期
		expired, err := am.jwtManager.IsTokenExpired(token)
		if err != nil {
			logger.Errorf("检查令牌过期时间失败: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "服务器内部错误",
			})
			c.Abort()
			return
		}

		if expired {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "认证令牌已过期",
			})
			c.Abort()
			return
		}

		// 将用户信息存储到上下文中
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// shouldSkipAuth 检查是否应该跳过认证
func (am *AuthMiddleware) shouldSkipAuth(path string) bool {
	for _, skipURL := range am.config.Security.SkipURLs {
		if strings.HasPrefix(path, skipURL) {
			return true
		}
	}
	return false
}

// RequireRole 角色验证中间件
func (am *AuthMiddleware) RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "用户未认证",
			})
			c.Abort()
			return
		}

		role, ok := userRole.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "服务器内部错误",
			})
			c.Abort()
			return
		}

		// 检查用户角色是否在允许的角色列表中
		hasRole := false
		for _, allowedRole := range roles {
			if role == allowedRole {
				hasRole = true
				break
			}
		}

		if !hasRole {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "权限不足",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequirePermission 权限验证中间件
func (am *AuthMiddleware) RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 这里可以实现更细粒度的权限控制
		// 例如检查用户是否有特定的权限
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "用户未认证",
			})
			c.Abort()
			return
		}

		// TODO: 实现权限检查逻辑
		// 这里可以根据用户ID和权限名称查询数据库
		// 或者从Redis缓存中获取用户权限信息

		c.Next()
	}
}

// GetCurrentUser 获取当前用户信息
func (am *AuthMiddleware) GetCurrentUser(c *gin.Context) *auth.Claims {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	email, _ := c.Get("email")
	role, _ := c.Get("role")

	return &auth.Claims{
		UserID:   userID.(uint),
		Username: username.(string),
		Email:    email.(string),
		Role:     role.(string),
	}
}
