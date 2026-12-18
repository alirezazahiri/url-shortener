package config

import (
	"fmt"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/file"
	koanf "github.com/knadh/koanf/v2"
)

func Load(configPath string) Config {
	cfg := Config{}

	k := koanf.New(".")

	// check the dotenv file and load its data into dotenv `envMap`
	dotenv := NewEnv(EnvPrefix, ".env")
	dotenv.Load()

	err := k.Load(confmap.Provider(defaultConfig, "."), nil)

	if err != nil {
		panic("failed to initialize the default config")
	}

	// medium precedence -> overwrite variables with yaml configs
	err = k.Load(file.Provider(configPath), yaml.Parser())

	if err != nil {
		panic("failed to read configurations from config.yml")
	}

	// highest precedence -> overwrite variables with what's inside .env file
	err = k.Load(confmap.Provider(map[string]any{
		"env":                 dotenv.Get("ENV"),
		"kms.secret_key":      dotenv.Get("KMS_SECRET_KEY"),
		"kms.tweak":           dotenv.Get("KMS_TWEAK"),
		"clickhouse.password": dotenv.Get("CLICKHOUSE_PASSWORD"),
		"rabbitmq.url":        dotenv.Get("RABBITMQ_URL"),
	}, "."), nil)

	if err != nil {
		panic("failed to load the env config")
	}

	// deserialize all the loaded data into the config variable
	err = k.Unmarshal("", &cfg)

	if err != nil {
		panic(fmt.Sprintf("failed to unmarshal the config: %w", err))
	}

	return cfg
}
