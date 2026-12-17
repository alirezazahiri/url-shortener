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

type Config struct {
	Env         string           `koanf:"env"`
	HTTPServer  HTTPServerConfig `koanf:"http_server"`
	KMSConfig   KMSConfig        `koanf:"kms"`
	RedisConfig RedisConfig      `koanf:"redis"`
}
