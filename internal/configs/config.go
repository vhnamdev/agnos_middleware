package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {

	// -------------------CONFIG DATABASE--------------------------
	Port             string `mapstructure:"PORT"`
	DBHost           string `mapstructure:"DB_HOST"`
	DBUser           string `mapstructure:"DB_USER"`
	DBPassword       string `mapstructure:"DB_PASSWORD"`
	DBName           string `mapstructure:"DB_NAME"`
	DBPort           string `mapstructure:"DB_PORT"`
	DBSSLMode        string `mapstructure:"DB_SSLMODE"`
	HospitalBaseURL string `mapstructure:"HOSPITAL_BASE_URL"`

	// --------------------CONFIG AUTHENTICATE-----------------------
	AccessTokenSecret    string        `mapstructure:"ACCESS_TOKEN_SECRET"`
	RefreshTokenSecret   string        `mapstructure:"REFRESH_TOKEN_SECRET"`
	AccessTokenDuration  time.Duration `mapstructure:"ACCESS_TOKEN_DURATION"`
	RefreshTokenDuration time.Duration `mapstructure:"REFRESH_TOKEN_DURATION"`
}

func LoadConfig() (config Config, err error) {
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}
