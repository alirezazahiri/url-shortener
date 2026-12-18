package config

const EnvPrefix = "USN_"

var defaultConfig = map[string]any{
	"rabbitmq.max_retries":    3,
	"rabbitmq.retry_delay_ms": 5000,
	"rabbitmq.prefetch_count": 10,
}
