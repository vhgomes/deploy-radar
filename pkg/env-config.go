package pkg

import (
	"github.com/spf13/viper"
)

type Config struct {
	DatabaseURL string `mapstructure:"DATABASE_URL"`
	DBHost      string `mapstructure:"DB_HOST"`
	DBPort      string `mapstructure:"DB_PORT"`
	DBUser      string `mapstructure:"DB_USER"`
	DBPassword  string `mapstructure:"DB_PASSWORD"`
	DBName      string `mapstructure:"DB_NAME"`
	DBSSLMode   string `mapstructure:"DB_SSL_MODE"`
	ServerPort  string `mapstructure:"SERVER_PORT"`
}

func LoadConfig() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("SERVER_PORT", "8080")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	if config.DBUser == "" {
		config.DBUser = viper.GetString("POSTGRES_USER")
	}
	if config.DBPassword == "" {
		config.DBPassword = viper.GetString("POSTGRES_PASSWORD")
	}
	if config.DBName == "" {
		config.DBName = viper.GetString("POSTGRES_DB")
	}
	if config.DBPort == "" {
		config.DBPort = viper.GetString("POSTGRES_PORT")
	}
	if config.DBHost == "" {
		config.DBHost = viper.GetString("POSTGRES_HOST")
	}

	return &config, nil
}
