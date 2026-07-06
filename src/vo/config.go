package vo

type Config struct {
	SecretKey string `env:"secretKey"`                               // 密钥
	FileKey   string `env:"fileKey"`                                 // 下载文件的密钥
	DbPath    string `env:"dbPath" envDefault:"./cz_db"`             // 数据库路径
	V4File    string `env:"v4File" envDefault:"cz88_public_v4.czdb"` // 数据库文件 v4
	V6File    string `env:"v6File" envDefault:"cz88_public_v6.czdb"` // 数据库文件 v6

	// 服务配置
	Host    string `env:"HOST" envDefault:"0.0.0.0"`   // 监听地址
	Port    string `env:"PORT" envDefault:"80"`        // 监听端口
	GinMode string `env:"GIN_MODE" envDefault:"debug"` // Gin模式(debug/release/test)

	// Redis配置
	RedisAddr      string `env:"REDIS_ADDR" envDefault:"localhost:6379"` // Redis地址
	RedisPassword  string `env:"REDIS_PASSWORD" envDefault:""`           // Redis密码
	RedisDB        int    `env:"REDIS_DB" envDefault:"0"`                // Redis数据库
	RedisCacheTime int    `env:"REDIS_CACHE_TIME" envDefault:"86400"`    // Redis缓存时间(秒)，默认24小时
	RedisEnabled   bool   `env:"REDIS_ENABLED" envDefault:"false"`       // 是否启用Redis缓存

	// Metrics持久化配置
	MetricsRedisEnabled bool   `env:"METRICS_REDIS_ENABLED" envDefault:"false"` // 是否启用Metrics Redis存储
	MetricsSaveInterval int64  `env:"METRICS_SAVE_INTERVAL" envDefault:"300"`   // Metrics保存间隔(秒)，默认5分钟
	MetricsAPIKey       string `env:"METRICS_API_KEY" envDefault:""`            // Metrics接口鉴权密钥，为空则不鉴权

	// 数据库定时更新配置
	DbUpdateEnabled  bool  `env:"DB_UPDATE_ENABLED" envDefault:"false"`  // 是否启用数据库定时更新
	DbUpdateInterval int64 `env:"DB_UPDATE_INTERVAL" envDefault:"86400"` // 数据库更新检查间隔(秒)，默认24小时
}
