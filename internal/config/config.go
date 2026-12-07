package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServer struct {
	Port string `yaml:"port"`
	Mode string `yaml:"mode"`
}

type Config struct {
	Env         string     `yaml:"env"`
	StoragePath string     `yaml:"storage"`
	HTTPServer  HTTPServer `yaml:"http"`
}

func LoadConfig() *Config {

	cfgPath := os.Getenv("CONFIG_PATH")

	if cfgPath == "" {
		flags := flag.String("config", "config/local.yaml", "config file path")

		flag.Parse()

		cfgPath = *flags

		if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
			log.Fatal("config file not found")
		}
	}

	var cfg Config

	if err := cleanenv.ReadConfig(cfgPath, &cfg); err != nil {
		log.Fatal(err)
	}

	return &cfg
}
