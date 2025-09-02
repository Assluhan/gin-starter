package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config 配置结构体
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Redisson RedissonConfig `mapstructure:"redisson"`
	RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"`
	Swagger  SwaggerConfig  `mapstructure:"swagger"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	SM2      SM2Config      `mapstructure:"sm2"`
	Security SecurityConfig  `mapstructure:"security"`
	OAuth    OAuthConfig    `mapstructure:"oauth"`
	OSS      OSSConfig      `mapstructure:"oss"`
	Report   ReportConfig   `mapstructure:"report"`
	Log      LogConfig      `mapstructure:"log"`
	Cron     CronConfig     `mapstructure:"cron"`
}

// AppConfig 应用配置
type AppConfig struct {
	Name            string        `mapstructure:"name"`
	Version         string        `mapstructure:"version"`
	Port            int           `mapstructure:"port"`
	Mode            string        `mapstructure:"mode"`
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	MaxHeaderBytes  int           `mapstructure:"max_header_bytes"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Enabled bool                        `mapstructure:"enabled"`
	Default DatabaseSourceConfig        `mapstructure:"default"`
	Sources map[string]DatabaseSourceConfig `mapstructure:"sources"`
}

// DatabaseSourceConfig 数据源配置
type DatabaseSourceConfig struct {
	Driver          string `mapstructure:"driver"`
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	Database        string `mapstructure:"database"`
	Charset         string `mapstructure:"charset"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
	LogLevel        string `mapstructure:"log_level"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Enabled        bool   `mapstructure:"enabled"`
	Host           string `mapstructure:"host"`
	Port           int    `mapstructure:"port"`
	Password       string `mapstructure:"password"`
	DB             int    `mapstructure:"db"`
	PoolSize       int    `mapstructure:"pool_size"`
	MinIdleConns   int    `mapstructure:"min_idle_conns"`
	DialTimeout    int    `mapstructure:"dial_timeout"`
	ReadTimeout    int    `mapstructure:"read_timeout"`
	WriteTimeout   int    `mapstructure:"write_timeout"`
}

// RedissonConfig Redisson配置
type RedissonConfig struct {
	Enabled       bool `mapstructure:"enabled"`
	LockTimeout   int  `mapstructure:"lock_timeout"`
	WaitTimeout   int  `mapstructure:"wait_timeout"`
	RetryInterval int  `mapstructure:"retry_interval"`
}

// RabbitMQConfig RabbitMQ配置
type RabbitMQConfig struct {
	Enabled            bool   `mapstructure:"enabled"`
	Host               string `mapstructure:"host"`
	Port               int    `mapstructure:"port"`
	Username           string `mapstructure:"username"`
	Password           string `mapstructure:"password"`
	VHost              string `mapstructure:"vhost"`
	PrefetchCount      int    `mapstructure:"prefetch_count"`
	ReconnectInterval  int    `mapstructure:"reconnect_interval"`
}

// SwaggerConfig Swagger配置
type SwaggerConfig struct {
	Enabled     bool     `mapstructure:"enabled"`
	Title       string   `mapstructure:"title"`
	Description string   `mapstructure:"description"`
	Version     string   `mapstructure:"version"`
	Host        string   `mapstructure:"host"`
	BasePath    string   `mapstructure:"base_path"`
	Schemes     []string `mapstructure:"schemes"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Enabled           bool   `mapstructure:"enabled"`
	Secret            string `mapstructure:"secret"`
	ExpireHours       int    `mapstructure:"expire_hours"`
	RefreshExpireHours int   `mapstructure:"refresh_expire_hours"`
	Issuer            string `mapstructure:"issuer"`
	Algorithm         string `mapstructure:"algorithm"`
}

// SM2Config 国密SM2配置
type SM2Config struct {
	PrivateKey string `mapstructure:"private_key"`
	PublicKey  string `mapstructure:"public_key"`
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	XSS       XSSConfig       `mapstructure:"xss"`
	CORS      CORSConfig      `mapstructure:"cors"`
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`
	SkipURLs  []string        `mapstructure:"skip_urls"`
}

// XSSConfig XSS防护配置
type XSSConfig struct {
	Enabled   bool     `mapstructure:"enabled"`
	WhiteList []string `mapstructure:"white_list"`
}

// CORSConfig CORS配置
type CORSConfig struct {
	Enabled          bool     `mapstructure:"enabled"`
	AllowedOrigins   []string `mapstructure:"allowed_origins"`
	AllowedMethods   []string `mapstructure:"allowed_methods"`
	AllowedHeaders   []string `mapstructure:"allowed_headers"`
	AllowCredentials bool     `mapstructure:"allow_credentials"`
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	Enabled            bool `mapstructure:"enabled"`
	RequestsPerMinute  int  `mapstructure:"requests_per_minute"`
}

// OAuthConfig 第三方登录配置
type OAuthConfig struct {
	GitHub     OAuthProviderConfig `mapstructure:"github"`
	Gitee      OAuthProviderConfig `mapstructure:"gitee"`
	WeChatOpen OAuthProviderConfig `mapstructure:"wechat_open"`
	QQ         OAuthProviderConfig `mapstructure:"qq"`
	DingTalk   OAuthProviderConfig `mapstructure:"dingtalk"`
}

// OAuthProviderConfig OAuth提供商配置
type OAuthProviderConfig struct {
	Enabled      bool   `mapstructure:"enabled"`
	ClientID     string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
	RedirectURL  string `mapstructure:"redirect_url"`
	AppID        string `mapstructure:"app_id"`
	AppKey       string `mapstructure:"app_key"`
}

// OSSConfig 对象存储配置
type OSSConfig struct {
	Default string      `mapstructure:"default"`
	Aliyun  AliyunConfig `mapstructure:"aliyun"`
	Minio   MinioConfig  `mapstructure:"minio"`
	Local   LocalConfig  `mapstructure:"local"`
}

// AliyunConfig 阿里云OSS配置
type AliyunConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	Endpoint        string `mapstructure:"endpoint"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	AccessKeySecret string `mapstructure:"access_key_secret"`
	BucketName      string `mapstructure:"bucket_name"`
	Domain          string `mapstructure:"domain"`
}

// MinioConfig Minio配置
type MinioConfig struct {
	Enabled          bool   `mapstructure:"enabled"`
	Endpoint         string `mapstructure:"endpoint"`
	AccessKeyID      string `mapstructure:"access_key_id"`
	SecretAccessKey  string `mapstructure:"secret_access_key"`
	BucketName       string `mapstructure:"bucket_name"`
	UseSSL           bool   `mapstructure:"use_ssl"`
}

// LocalConfig 本地存储配置
type LocalConfig struct {
	Enabled      bool   `mapstructure:"enabled"`
	UploadPath   string `mapstructure:"upload_path"`
	MaxFileSize  int64  `mapstructure:"max_file_size"`
}

// ReportConfig 报表配置
type ReportConfig struct {
	Enabled    bool        `mapstructure:"enabled"`
	Excel      ExcelConfig `mapstructure:"excel"`
	PDF        PDFConfig   `mapstructure:"pdf"`
	ExportPath string      `mapstructure:"export_path"`
}

// ExcelConfig Excel配置
type ExcelConfig struct {
	MaxRows int `mapstructure:"max_rows"`
	MaxCols int `mapstructure:"max_cols"`
}

// PDFConfig PDF配置
type PDFConfig struct {
	Enabled      bool   `mapstructure:"enabled"`
	TemplatePath string `mapstructure:"template_path"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string     `mapstructure:"level"`
	Format string     `mapstructure:"format"`
	Output string     `mapstructure:"output"`
	File   FileConfig `mapstructure:"file"`
}

// FileConfig 文件配置
type FileConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	Path       string `mapstructure:"path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxAge     int    `mapstructure:"max_age"`
	MaxBackups int    `mapstructure:"max_backups"`
	Compress   bool   `mapstructure:"compress"`
}

// CronConfig 定时任务配置
type CronConfig struct {
	Enabled  bool        `mapstructure:"enabled"`
	Timezone string      `mapstructure:"timezone"`
	Jobs     []CronJob   `mapstructure:"jobs"`
}

// CronJob 定时任务
type CronJob struct {
	Name    string `mapstructure:"name"`
	Schedule string `mapstructure:"schedule"`
	Enabled bool   `mapstructure:"enabled"`
}

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &config, nil
}

// GetDSN 获取数据库连接字符串
func (d *DatabaseSourceConfig) GetDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		d.Username, d.Password, d.Host, d.Port, d.Database, d.Charset)
}

// GetRedisAddr 获取Redis地址
func (r *RedisConfig) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}
