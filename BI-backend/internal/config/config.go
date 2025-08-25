package config

import (
	"log"

	"github.com/spf13/viper"
)

type MySQLConfig struct {
	DSN string `mapstructure:"dsn"`
}

type AppConfig struct {
	Port        int         `mapstructure:"port"`
	MySQL       MySQLConfig `mapstructure:"mysql"`
	ExcelBase   string      `mapstructure:"excel_base"`
	AllowCORS   bool        `mapstructure:"allow_cors"`
}

var C AppConfig

func Init() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AutomaticEnv()

	// defaults
	viper.SetDefault("port", 8080)
	viper.SetDefault("allow_cors", true)
	viper.SetDefault("excel_base", ".")

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("config file not found, using defaults & env: %v", err)
	}
	if err := viper.Unmarshal(&C); err != nil {
		log.Fatalf("config unmarshal error: %v", err)
	}
}