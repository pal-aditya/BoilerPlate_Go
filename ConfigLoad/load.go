package Configload

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Http struct {
	Addr string `yaml:"addr" env-required:"true"`
}

type Config struct {
	Db   string `yaml:"db" env-required:"true"`
	Env  string `yaml:"env" env-required:"true" env-default:"local"`
	Http `yaml:"addr" env-required:"true"`
}

func Mustload() *Config {
	var ConfigPath string
	if ConfigPath == "" {
		flags := flag.String("config", "", "Path to Config")
		flag.Parse()
		ConfigPath = *flags
		if ConfigPath == "" {
			log.Fatal("Empty Config File")
		}
	}
	if _, err := os.Stat(ConfigPath); os.IsNotExist(err) {
		log.Fatal("File does not exist", err.Error())
	}
	var cfg Config
	err := cleanenv.ReadConfig(ConfigPath, &cfg)
	if err != nil {
		log.Fatal("Cannot parse the Config", err.Error())
	}
	return &cfg
}
