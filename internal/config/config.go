package config

type HTTPServerConfig struct {
	Port uint `koanf:"port"`
}

type KMSConfig struct {
	Secret string `koanf:"secret_key"`
}

type Config struct {
	Env        string           `koanf:"env"`
	HTTPServer HTTPServerConfig `koanf:"http_server"`
	KMSConfig  KMSConfig        `koanf:"kms"`
}
