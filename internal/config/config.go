package config

type HTTPServerConfig struct {
	Port uint `koanf:"port"`
}

type KMSConfig struct {
	Secret string `koanf:"secret_key"`
	Tweak  string `koanf:"tweak"`
}

type RedisConfig struct {
	IDRedis  string   `koanf:"id_redis"`
	URLRedis []string `koanf:"url_redis"`
}

type ClickhouseConfig struct {
	Address  string `koanf:"address"`
	Database string `koanf:"database"`
	Username string `koanf:"username"`
	Password string `koanf:"password"`
}

type RabbitMQConfig struct {
	URL          string `koanf:"url"`
	Exchange     string `koanf:"exchange"`
	ExchangeType string `koanf:"exchange_type"`

	Queue      string `koanf:"queue"`
	RoutingKey string `koanf:"routing_key"`

	DeadLetterExchange   string `koanf:"dlx"`
	DeadLetterQueue      string `koanf:"dlq"`
	DeadLetterRoutingKey string `koanf:"dlq_routing_key"`

	PrefetchCount int `koanf:"prefetch_count"`
}

type Config struct {
	Env              string           `koanf:"env"`
	HTTPServer       HTTPServerConfig `koanf:"http_server"`
	KMSConfig        KMSConfig        `koanf:"kms"`
	RedisConfig      RedisConfig      `koanf:"redis"`
	ClickhouseConfig ClickhouseConfig `koanf:"clickhouse"`
	RabbitMQConfig   RabbitMQConfig   `koanf:"rabbitmq"`
}
