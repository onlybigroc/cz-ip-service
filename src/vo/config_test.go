package vo

import "testing"

func validTestConfig() *Config {
	return &Config{
		SecretKey:           "secret",
		FileKey:             "file",
		DbPath:              "./cz_db",
		V4File:              "cz88_public_v4.czdb",
		V6File:              "cz88_public_v6.czdb",
		Host:                "0.0.0.0",
		Port:                "80",
		GinMode:             "debug",
		RedisAddr:           "localhost:6379",
		RedisCacheTime:      86400,
		MetricsSaveInterval: 300,
		DbUpdateInterval:    86400,
	}
}

func TestConfigValidateRequiresSecretKey(t *testing.T) {
	cfg := validTestConfig()
	cfg.SecretKey = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject empty secretKey")
	}
}

func TestConfigValidateRejectsInvalidPort(t *testing.T) {
	cfg := validTestConfig()
	cfg.Port = "70000"
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject invalid port")
	}
}

func TestConfigValidateAllowsMetricsRedisWithoutQueryCache(t *testing.T) {
	cfg := validTestConfig()
	cfg.RedisEnabled = false
	cfg.MetricsRedisEnabled = true
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate should allow metrics Redis without query cache: %v", err)
	}
}
