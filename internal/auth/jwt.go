package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"time"

	"github.com/gin-starter/gin-starter/internal/config"
	"github.com/gin-starter/gin-starter/pkg/logger"
	"github.com/golang-jwt/jwt/v5"
	"github.com/tjfoc/gmsm/sm2"
	"github.com/tjfoc/gmsm/x509"
)

// JWTManager JWT管理器
type JWTManager struct {
	config     *config.JWTConfig
	sm2Config  *config.SM2Config
	privateKey interface{}
	publicKey  interface{}
}

// Claims JWT声明
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// NewJWTManager 创建JWT管理器
func NewJWTManager(cfg *config.Config) (*JWTManager, error) {
	manager := &JWTManager{
		config:    &cfg.JWT,
		sm2Config: &cfg.SM2,
	}

	// 根据算法初始化密钥
	switch cfg.JWT.Algorithm {
	case "sm2":
		if err := manager.initSM2Keys(); err != nil {
			return nil, err
		}
	case "rs256":
		if err := manager.initRSAKeys(); err != nil {
			return nil, err
		}
	case "hs256":
		// HS256不需要密钥对
	default:
		return nil, fmt.Errorf("不支持的JWT算法: %s", cfg.JWT.Algorithm)
	}

	return manager, nil
}

// initSM2Keys 初始化SM2密钥
func (j *JWTManager) initSM2Keys() error {
	if j.sm2Config.PrivateKey == "" || j.sm2Config.PublicKey == "" {
		// 生成新的SM2密钥对
		privateKey, err := sm2.GenerateKey(rand.Reader)
		if err != nil {
			return fmt.Errorf("生成SM2私钥失败: %w", err)
		}

		// 编码私钥
		privateKeyBytes, err := x509.MarshalSM2PrivateKey(privateKey, nil)
		if err != nil {
			return fmt.Errorf("编码SM2私钥失败: %w", err)
		}

		privateKeyPEM := pem.EncodeToMemory(&pem.Block{
			Type:  "SM2 PRIVATE KEY",
			Bytes: privateKeyBytes,
		})

		// 编码公钥
		publicKeyBytes, err := x509.MarshalSM2PublicKey(&privateKey.PublicKey)
		if err != nil {
			return fmt.Errorf("编码SM2公钥失败: %w", err)
		}

		publicKeyPEM := pem.EncodeToMemory(&pem.Block{
			Type:  "SM2 PUBLIC KEY",
			Bytes: publicKeyBytes,
		})

		j.privateKey = privateKey
		j.publicKey = &privateKey.PublicKey

		logger.Infof("生成新的SM2密钥对:\n私钥: %s\n公钥: %s", string(privateKeyPEM), string(publicKeyPEM))
	} else {
		// 解析现有的SM2密钥
		privateKey, err := j.parseSM2PrivateKey(j.sm2Config.PrivateKey)
		if err != nil {
			return fmt.Errorf("解析SM2私钥失败: %w", err)
		}

		publicKey, err := j.parseSM2PublicKey(j.sm2Config.PublicKey)
		if err != nil {
			return fmt.Errorf("解析SM2公钥失败: %w", err)
		}

		j.privateKey = privateKey
		j.publicKey = publicKey
	}

	return nil
}

// initRSAKeys 初始化RSA密钥
func (j *JWTManager) initRSAKeys() error {
	// 生成新的RSA密钥对
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("生成RSA私钥失败: %w", err)
	}

	j.privateKey = privateKey
	j.publicKey = &privateKey.PublicKey

	return nil
}

// parseSM2PrivateKey 解析SM2私钥
func (j *JWTManager) parseSM2PrivateKey(privateKeyPEM string) (*sm2.PrivateKey, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return nil, fmt.Errorf("解析PEM块失败")
	}

	privateKey, err := x509.ParseSM2PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析SM2私钥失败: %w", err)
	}

	return privateKey, nil
}

// parseSM2PublicKey 解析SM2公钥
func (j *JWTManager) parseSM2PublicKey(publicKeyPEM string) (*sm2.PublicKey, error) {
	block, _ := pem.Decode([]byte(publicKeyPEM))
	if block == nil {
		return nil, fmt.Errorf("解析PEM块失败")
	}

	publicKey, err := x509.ParseSM2PublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析SM2公钥失败: %w", err)
	}

	return publicKey, nil
}

// GenerateToken 生成JWT令牌
func (j *JWTManager) GenerateToken(userID uint, username, email, role string) (string, error) {
	claims := &Claims{
		UserID:   userID,
		Username: username,
		Email:    email,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(j.config.ExpireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    j.config.Issuer,
		},
	}

	var token *jwt.Token

	switch j.config.Algorithm {
	case "sm2":
		token = jwt.NewWithClaims(jwt.SigningMethodES256, claims)
		token.Header["alg"] = "ES256"
		token.Header["kid"] = "sm2"
	case "rs256":
		token = jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	case "hs256":
		token = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	default:
		return "", fmt.Errorf("不支持的JWT算法: %s", j.config.Algorithm)
	}

	var signedString string
	var err error

	switch j.config.Algorithm {
	case "sm2":
		signedString, err = token.SignedString(j.privateKey)
	case "rs256":
		signedString, err = token.SignedString(j.privateKey)
	case "hs256":
		signedString, err = token.SignedString([]byte(j.config.Secret))
	}

	if err != nil {
		return "", fmt.Errorf("签名JWT令牌失败: %w", err)
	}

	return signedString, nil
}

// GenerateRefreshToken 生成刷新令牌
func (j *JWTManager) GenerateRefreshToken(userID uint) (string, error) {
	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(j.config.RefreshExpireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    j.config.Issuer,
		},
	}

	var token *jwt.Token

	switch j.config.Algorithm {
	case "sm2":
		token = jwt.NewWithClaims(jwt.SigningMethodES256, claims)
		token.Header["alg"] = "ES256"
		token.Header["kid"] = "sm2"
	case "rs256":
		token = jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	case "hs256":
		token = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	default:
		return "", fmt.Errorf("不支持的JWT算法: %s", j.config.Algorithm)
	}

	var signedString string
	var err error

	switch j.config.Algorithm {
	case "sm2":
		signedString, err = token.SignedString(j.privateKey)
	case "rs256":
		signedString, err = token.SignedString(j.privateKey)
	case "hs256":
		signedString, err = token.SignedString([]byte(j.config.Secret))
	}

	if err != nil {
		return "", fmt.Errorf("签名刷新令牌失败: %w", err)
	}

	return signedString, nil
}

// ValidateToken 验证JWT令牌
func (j *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	var token *jwt.Token
	var err error

	switch j.config.Algorithm {
	case "sm2":
		token, err = jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodECDSA); !ok {
				return nil, fmt.Errorf("不支持的签名方法: %v", token.Header["alg"])
			}
			return j.publicKey, nil
		})
	case "rs256":
		token, err = jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("不支持的签名方法: %v", token.Header["alg"])
			}
			return j.publicKey, nil
		})
	case "hs256":
		token, err = jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("不支持的签名方法: %v", token.Header["alg"])
			}
			return []byte(j.config.Secret), nil
		})
	default:
		return nil, fmt.Errorf("不支持的JWT算法: %s", j.config.Algorithm)
	}

	if err != nil {
		return nil, fmt.Errorf("解析JWT令牌失败: %w", err)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("无效的JWT令牌")
}

// RefreshToken 刷新令牌
func (j *JWTManager) RefreshToken(refreshToken string) (string, error) {
	claims, err := j.ValidateToken(refreshToken)
	if err != nil {
		return "", fmt.Errorf("验证刷新令牌失败: %w", err)
	}

	// 生成新的访问令牌
	return j.GenerateToken(claims.UserID, claims.Username, claims.Email, claims.Role)
}

// GetTokenExpiration 获取令牌过期时间
func (j *JWTManager) GetTokenExpiration(tokenString string) (time.Time, error) {
	claims, err := j.ValidateToken(tokenString)
	if err != nil {
		return time.Time{}, err
	}

	return claims.ExpiresAt.Time, nil
}

// IsTokenExpired 检查令牌是否过期
func (j *JWTManager) IsTokenExpired(tokenString string) (bool, error) {
	expiration, err := j.GetTokenExpiration(tokenString)
	if err != nil {
		return true, err
	}

	return time.Now().After(expiration), nil
}
