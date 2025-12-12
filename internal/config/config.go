package config

import (
	"log"
	"os"

	"github.com/spf13/viper"

)

type Config struct {
	DBUrl                    string `mapstructure:"DATABASE_URL"`
	RedisAddr                string `mapstructure:"REDIS_ADDR"`
	Port                     string `mapstructure:"PORT"`
	JWTSecret                string `mapstructure:"JWT_SECRET"`
	AzureConnStr             string `mapstructure:"AZURE_STORAGE_CONNECTION_STRING"`
	
	// Container Khusus Hadith (Menjadi Container Utama)
	AzureContainerHadithName string `mapstructure:"AZURE_CONTAINER_HADITH_NAME"`
	
	// Path penyimpanan gambar di dalam container
	HadithImagesPath         string `mapstructure:"HADITH_IMAGES_PATH"`
}

func LoadConfig() *Config {
	viper.AutomaticEnv()
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.AddConfigPath(".")
	viper.AddConfigPath("../../")
	viper.AddConfigPath("../")
	viper.AddConfigPath("/app")

	if err := viper.ReadInConfig(); err != nil {
		log.Println("Info: .env file not found, relying on System Environment Variables")
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Fatal("Failed to parse config:", err)
	}

	if config.DBUrl == "" {
		config.DBUrl = os.Getenv("DATABASE_URL")
	}
	if config.RedisAddr == "" {
		config.RedisAddr = os.Getenv("REDIS_ADDR")
	}
	if config.Port == "" {
		config.Port = os.Getenv("PORT")
	}
	if config.JWTSecret == "" {
		config.JWTSecret = os.Getenv("JWT_SECRET")
	}
	if config.AzureConnStr == "" {
		config.AzureConnStr = os.Getenv("AZURE_STORAGE_CONNECTION_STRING")
	}

	// Default Container Hadeed
	if config.AzureContainerHadithName == "" {
		envVal := os.Getenv("AZURE_CONTAINER_HADITH_NAME")
		if envVal != "" {
			config.AzureContainerHadithName = envVal
		} else {
			config.AzureContainerHadithName = "hadeed"
		}
	}
	
	// Default Path
	if config.HadithImagesPath == "" {
		config.HadithImagesPath = "images/"
	}

	if config.DBUrl == "" {
		log.Fatal("FATAL: DATABASE_URL is empty. Please check your docker-compose.yml")
	}

	return &config
}