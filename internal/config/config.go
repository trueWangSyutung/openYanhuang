package config

import (
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	Redis         RedisConfig
	JWT           JWTConfig
	Auth          AuthConfig
	Telemetry     TelemetryConfig
	Security      SecurityConfig
	GeoIP         GeoIPConfig
	Observability ObservabilityConfig
	Notification  NotificationConfig
	Analytics     AnalyticsConfig
	Audit         AuditConfig
	AI            AIConfig
}

type ServerConfig struct {
	Port           int
	Mode           string   // debug, release, test
	AllowedOrigins []string `mapstructure:"allowed_origins"`
	TrustedProxies []string `mapstructure:"trusted_proxies"`
	MaxBodySizeMB  int      `mapstructure:"max_body_size_mb"`
}

type DatabaseConfig struct {
	DSN string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret     string
	Expiration int // 小时
}

type AuthConfig struct {
	AllowRegister bool `mapstructure:"allow_register"`
}

type TelemetryConfig struct {
	OnlineThresholdMinutes int `mapstructure:"online_threshold_minutes"`
	TouchThrottleSeconds   int `mapstructure:"touch_throttle_seconds"`
	EventRetentionDays     int `mapstructure:"event_retention_days"`
	MaxEventValueBytes     int `mapstructure:"max_event_value_bytes"`
	MaxEventsPerBatch      int `mapstructure:"max_events_per_batch"`
	MaxPropertiesPerEvent  int `mapstructure:"max_properties_per_event"`
}

type SecurityConfig struct {
	EncryptionKey string `mapstructure:"encryption_key"`
}

type GeoIPConfig struct {
	DatabasePath string `mapstructure:"database_path"`
	CacheTTL     int    `mapstructure:"cache_ttl"`
}

type ObservabilityConfig struct {
	PrometheusEnabled bool    `mapstructure:"prometheus_enabled"`
	OTelEndpoint      string  `mapstructure:"otel_endpoint"`
	OTelServiceName   string  `mapstructure:"otel_service_name"`
	SampleRatio       float64 `mapstructure:"sample_ratio"`
}

type AnalyticsConfig struct {
	DatabaseDSN    string `mapstructure:"database_dsn"`
	MaxRows        int    `mapstructure:"max_rows"`
	TimeoutSeconds int    `mapstructure:"timeout_seconds"`
	CacheTTL       int    `mapstructure:"cache_ttl"`
}

type AuditConfig struct {
	RetentionDays int `mapstructure:"retention_days"`
	MaxExportRows int `mapstructure:"max_export_rows"`
}

type AIConfig struct {
	Enabled                   bool    `mapstructure:"enabled"`
	Provider                  string  `mapstructure:"provider"`
	BaseURL                   string  `mapstructure:"base_url"`
	APIKey                    string  `mapstructure:"api_key"`
	Model                     string  `mapstructure:"model"`
	Temperature               float64 `mapstructure:"temperature"`
	MaxTokens                 int     `mapstructure:"max_tokens"`
	TimeoutSeconds            int     `mapstructure:"timeout_seconds"`
	RateLimitPerHour          int     `mapstructure:"rate_limit_per_hour"`
	GlobalConcurrency         int     `mapstructure:"global_concurrency"`
	GlobalDailyTokenBudget    int64   `mapstructure:"global_daily_token_budget"`
	ProjectDailyTokenBudget   int64   `mapstructure:"project_daily_token_budget"`
	ProjectMonthlyTokenBudget int64   `mapstructure:"project_monthly_token_budget"`
	SchemaCacheTTL            int     `mapstructure:"schema_cache_ttl"`
	NL2SQLEnabled             bool    `mapstructure:"nl2sql_enabled"`
	InsightEnabled            bool    `mapstructure:"insight_enabled"`
	ProposalEnabled           bool    `mapstructure:"proposal_enabled"`
	InspectionEnabled         bool    `mapstructure:"inspection_enabled"`
	InspectionIntervalMinutes int     `mapstructure:"inspection_interval_minutes"`
	InspectionSilenceMinutes  int     `mapstructure:"inspection_silence_minutes"`
	InspectionThreshold       float64 `mapstructure:"inspection_threshold"`
}

type NotificationConfig struct {
	TimeoutCheckSeconds int `mapstructure:"timeout_check_seconds"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/yanhuang")

	viper.SetEnvPrefix("YANHUANG")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// 显式绑定嵌套配置项，保证仅通过环境变量也能完整加载
	for _, key := range []string{
		"server.port",
		"server.mode",
		"server.allowed_origins",
		"server.trusted_proxies",
		"server.max_body_size_mb",
		"database.dsn",
		"redis.addr",
		"redis.password",
		"redis.db",
		"jwt.secret",
		"jwt.expiration",
		"auth.allow_register",
		"telemetry.online_threshold_minutes",
		"telemetry.touch_throttle_seconds",
		"telemetry.event_retention_days",
		"telemetry.max_event_value_bytes",
		"telemetry.max_events_per_batch",
		"telemetry.max_properties_per_event",
		"security.encryption_key",
		"geoip.database_path",
		"geoip.cache_ttl",
		"observability.prometheus_enabled",
		"observability.otel_endpoint",
		"observability.otel_service_name",
		"observability.sample_ratio",
		"notification.timeout_check_seconds",
		"analytics.database_dsn",
		"analytics.max_rows",
		"analytics.timeout_seconds",
		"analytics.cache_ttl",
		"audit.retention_days",
		"audit.max_export_rows",
		"ai.enabled",
		"ai.provider",
		"ai.base_url",
		"ai.api_key",
		"ai.model",
		"ai.temperature",
		"ai.max_tokens",
		"ai.timeout_seconds",
		"ai.rate_limit_per_hour",
		"ai.global_concurrency",
		"ai.global_daily_token_budget",
		"ai.project_daily_token_budget",
		"ai.project_monthly_token_budget",
		"ai.schema_cache_ttl",
		"ai.nl2sql_enabled",
		"ai.insight_enabled",
		"ai.proposal_enabled",
		"ai.inspection_enabled",
		"ai.inspection_interval_minutes",
		"ai.inspection_silence_minutes",
		"ai.inspection_threshold",
	} {
		_ = viper.BindEnv(key)
	}

	// 设置默认值
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("server.allowed_origins", []string{"http://localhost:3000", "http://127.0.0.1:3000"})
	viper.SetDefault("server.max_body_size_mb", 20)
	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("jwt.expiration", 24)
	viper.SetDefault("auth.allow_register", false)
	viper.SetDefault("telemetry.online_threshold_minutes", 5)
	viper.SetDefault("telemetry.touch_throttle_seconds", 60)
	viper.SetDefault("telemetry.event_retention_days", 90)
	viper.SetDefault("telemetry.max_event_value_bytes", 10*1024*1024)
	viper.SetDefault("telemetry.max_events_per_batch", 100)
	viper.SetDefault("telemetry.max_properties_per_event", 100)
	viper.SetDefault("geoip.database_path", "geoip.mmdb")
	viper.SetDefault("geoip.cache_ttl", 300)
	viper.SetDefault("observability.prometheus_enabled", true)
	viper.SetDefault("observability.otel_service_name", "yanhuang-api")
	viper.SetDefault("observability.sample_ratio", 0.1)
	viper.SetDefault("notification.timeout_check_seconds", 60)
	viper.SetDefault("analytics.max_rows", 1000)
	viper.SetDefault("analytics.timeout_seconds", 5)
	viper.SetDefault("analytics.cache_ttl", 30)

	viper.SetDefault("audit.retention_days", 180)
	viper.SetDefault("audit.max_export_rows", 10000)
	viper.SetDefault("ai.enabled", false)
	viper.SetDefault("ai.provider", "openai")
	viper.SetDefault("ai.base_url", "https://api.openai.com/v1")
	viper.SetDefault("ai.model", "gpt-4o-mini")
	viper.SetDefault("ai.temperature", 0.1)
	viper.SetDefault("ai.max_tokens", 2048)
	viper.SetDefault("ai.timeout_seconds", 30)
	viper.SetDefault("ai.rate_limit_per_hour", 100)
	viper.SetDefault("ai.global_concurrency", 4)
	viper.SetDefault("ai.global_daily_token_budget", 2000000)
	viper.SetDefault("ai.project_daily_token_budget", 500000)
	viper.SetDefault("ai.project_monthly_token_budget", 8000000)
	viper.SetDefault("ai.schema_cache_ttl", 3600)
	viper.SetDefault("ai.nl2sql_enabled", true)
	viper.SetDefault("ai.insight_enabled", true)
	viper.SetDefault("ai.proposal_enabled", true)
	viper.SetDefault("ai.inspection_enabled", true)
	viper.SetDefault("ai.inspection_interval_minutes", 60)
	viper.SetDefault("ai.inspection_silence_minutes", 360)
	viper.SetDefault("ai.inspection_threshold", 30.0)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	if cfg.Server.MaxBodySizeMB <= 0 {
		cfg.Server.MaxBodySizeMB = 20
	}
	if cfg.Telemetry.OnlineThresholdMinutes <= 0 {
		cfg.Telemetry.OnlineThresholdMinutes = 5
	}
	if cfg.Telemetry.TouchThrottleSeconds <= 0 {
		cfg.Telemetry.TouchThrottleSeconds = 60
	}
	if cfg.Telemetry.EventRetentionDays <= 0 {
		cfg.Telemetry.EventRetentionDays = 90
	}
	if cfg.Telemetry.MaxEventValueBytes <= 0 {
		cfg.Telemetry.MaxEventValueBytes = 10 * 1024 * 1024
	}
	if cfg.Telemetry.MaxEventsPerBatch <= 0 {
		cfg.Telemetry.MaxEventsPerBatch = 100
	}
	if cfg.Telemetry.MaxPropertiesPerEvent <= 0 {
		cfg.Telemetry.MaxPropertiesPerEvent = 100
	}
	if cfg.GeoIP.CacheTTL <= 0 {
		cfg.GeoIP.CacheTTL = 300
	}
	if cfg.GeoIP.DatabasePath == "" {
		cfg.GeoIP.DatabasePath = "geoip.mmdb"
	}
	if cfg.Observability.OTelServiceName == "" {
		cfg.Observability.OTelServiceName = "yanhuang-api"
	}
	if cfg.Notification.TimeoutCheckSeconds <= 0 {
		cfg.Notification.TimeoutCheckSeconds = 60
	}
	if cfg.Observability.SampleRatio <= 0 || cfg.Observability.SampleRatio > 1 {
		cfg.Observability.SampleRatio = 0.1
	}
	if cfg.Analytics.MaxRows <= 0 || cfg.Analytics.MaxRows > 5000 {
		cfg.Analytics.MaxRows = 1000
	}
	if cfg.Analytics.TimeoutSeconds <= 0 || cfg.Analytics.TimeoutSeconds > 30 {
		cfg.Analytics.TimeoutSeconds = 5
	}
	if cfg.Analytics.CacheTTL <= 0 {
		cfg.Analytics.CacheTTL = 30
	}
	if cfg.Audit.RetentionDays <= 0 || cfg.Audit.RetentionDays > 3650 {
		cfg.Audit.RetentionDays = 180
	}
	if cfg.Audit.MaxExportRows <= 0 || cfg.Audit.MaxExportRows > 100000 {
		cfg.Audit.MaxExportRows = 10000
	}
	if cfg.AI.BaseURL == "" {
		cfg.AI.BaseURL = "https://api.openai.com/v1"
	}
	if cfg.AI.Provider == "" {
		cfg.AI.Provider = "openai"
	}
	if cfg.AI.Model == "" {
		cfg.AI.Model = "gpt-4o-mini"
	}
	if cfg.AI.MaxTokens <= 0 || cfg.AI.MaxTokens > 16384 {
		cfg.AI.MaxTokens = 2048
	}
	if cfg.AI.TimeoutSeconds <= 0 || cfg.AI.TimeoutSeconds > 120 {
		cfg.AI.TimeoutSeconds = 30
	}
	if cfg.AI.RateLimitPerHour <= 0 {
		cfg.AI.RateLimitPerHour = 100
	}
	if cfg.AI.GlobalConcurrency <= 0 || cfg.AI.GlobalConcurrency > 32 {
		cfg.AI.GlobalConcurrency = 4
	}
	if cfg.AI.SchemaCacheTTL <= 0 {
		cfg.AI.SchemaCacheTTL = 3600
	}
	if cfg.AI.InspectionIntervalMinutes <= 0 {
		cfg.AI.InspectionIntervalMinutes = 60
	}
	if cfg.AI.InspectionSilenceMinutes <= 0 {
		cfg.AI.InspectionSilenceMinutes = 360
	}
	if cfg.AI.InspectionThreshold <= 0 {
		cfg.AI.InspectionThreshold = 30
	}

	// 字符串形式的环境变量覆盖列表配置（逗号分隔）
	if v := os.Getenv("YANHUANG_SERVER_ALLOWED_ORIGINS"); v != "" {
		cfg.Server.AllowedOrigins = splitList(v)
	}
	if v := os.Getenv("YANHUANG_SERVER_TRUSTED_PROXIES"); v != "" {
		cfg.Server.TrustedProxies = splitList(v)
	}
	if v := os.Getenv("YANHUANG_AUTH_ALLOW_REGISTER"); v != "" {
		cfg.Auth.AllowRegister = strings.EqualFold(v, "true") || v == "1"
	}

	return &cfg, nil
}

func splitList(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
