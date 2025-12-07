package config

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env         string        `yaml:"env" env-default:"local"`
	StoragePath string        `yaml:"storage_path" env-required:"./data"`
	TokenTTL    time.Duration `yaml:"tokenTTL"env-required: "true"`
	GRPC        GRPCConfig    `yaml:"grpc"`
}
type GRPCConfig struct {
	port    int           `yaml:"port"`
	timeout time.Duration `yaml:"timeout"`
}

// название функции Mast принято в случае, когда функция не отдаёт ошибку, а вызывает панику

// Загрузка конфигов
func MustLoad() *Config {
	var cfg Config
	path := featchConfigPath()
	if path == "" {
		panic("config path is empty")
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		panic("config path is does not exist: " + path)
	}
	err := cleanenv.ReadConfig(path, &cfg)
	if err != nil {
		panic(fmt.Sprintf("failed to read config: %v", err))
	}

	return &cfg
}

func featchConfigPath() string {
	var res string

	//  --config="path/to/config.yaml"

	flag.StringVar(&res, "config", "", "path to config file")
	flag.Parse()

	if res == "" {
		res = os.Getenv("CONFIG_PATH")
	}
	return res
}
