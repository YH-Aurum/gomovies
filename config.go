package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"gopkg.in/yaml.v2"
)

// Samma upplägg som gohockey:
// 1. config.yaml (eller config<RUNENVIRONMENT>.yaml)
// 2. miljövariabler (.env lokalt) skriver över
type Config struct {
	Database struct {
		File     string `yaml:"file" envconfig:"DB_FILE"`
		Username string `yaml:"sql-user" envconfig:"DB_USERNAME"`
		Password string `yaml:"sql-pass" envconfig:"DB_PASSWORD"`
		Database string `yaml:"sql-database" envconfig:"DB_DATABASE"`
		Server   string `yaml:"sql-server" envconfig:"DB_SERVER"`
		Port     int    `yaml:"sql-port" envconfig:"DB_PORT"`
	} `yaml:"database"`

	Redis struct {
		Server string `yaml:"server" envconfig:"REDIS_SERVER"`
	} `yaml:"redis"`
}

func readConfig(cfg *Config) {
	godotenv.Load()
	readFile(cfg)
	readEnv(cfg)

	// Skriv aldrig ut lösenordet i loggen
	fmt.Printf("databas: file=%q server=%q database=%q\n",
		cfg.Database.File, cfg.Database.Server, cfg.Database.Database)
}

func configFileName() string {
	// Rättat: filerna heter .yaml (i gohockey letade koden efter .yml)
	fileName := "config.yaml"
	if s := os.Getenv("RUNENVIRONMENT"); len(s) > 0 {
		fileName = "config" + s + ".yaml"
	}
	return fileName
}

func readFile(cfg *Config) {
	f, err := os.Open(configFileName())
	if err != nil {
		fmt.Printf("hittar inte %s, använder bara miljövariabler\n", configFileName())
		return
	}
	defer f.Close()
	yaml.NewDecoder(f).Decode(cfg)
}

func readEnv(cfg *Config) {
	envconfig.Process("", cfg)
}
