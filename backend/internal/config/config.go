package config

import (
    "log"
    "github.com/spf13/viper"
)

type Config struct {
    Port        string `mapstructure:"PORT"`
    DatabaseURL string `mapstructure:"DATABASE_URL"`
    RedisURL    string `mapstructure:"REDIS_URL"`
    JWTSecret   string `mapstructure:"JWT_SECRET"`
    BaseURL     string `mapstructure:"BASE_URL"` // e.g. https://lnk.io
}

func Load() *Config {
    viper.SetConfigFile(".env")
    viper.AutomaticEnv()

    if err := viper.ReadInConfig(); err != nil {
        log.Println("No .env file found, reading from environment")
    }

    cfg := &Config{}
    if err := viper.Unmarshal(cfg); err != nil {
        log.Fatalf("Unable to decode config: %v", err)
    }
    return cfg
}