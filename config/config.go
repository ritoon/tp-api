package config

import "github.com/spf13/viper"

type Config struct {
	Port      string
	JWTSecret string `mapstructure:"jwt_secret"`
	DBName    string `mapstructure:"db_name"`
}

func Load() (*Config, error) {
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	// Find and read the config file
	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
	}

	var C Config
	err = viper.Unmarshal(&C)
	if err != nil {
		return nil, err
	}
	return &C, nil
}
