package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

var globalConfig *Config

type Config struct {
	DatabaseHost     string
	DatabasePort     string
	DatabaseName     string
	DatabaseUser     string
	DatabasePassword string
	ServerIP         string
	RestApiPort      string
	RestApiPortSSL   string
}

func loadConfigFromEnv() Config {
	config := Config{
		DatabaseHost:     os.Getenv("DATABASE_HOST"),
		DatabasePort:     os.Getenv("DATABASE_PORT"),
		DatabaseName:     os.Getenv("DATABASE_NAME"),
		DatabaseUser:     os.Getenv("DATABASE_USER"),
		DatabasePassword: os.Getenv("DATABASE_PASSWORD"),

		ServerIP:       os.Getenv("SERVER_IP"),
		RestApiPort:    os.Getenv("REST_API_PORT"),
		RestApiPortSSL: os.Getenv("REST_API_PORT_SSL"),
	}

	return config
}

func loadConfigFromDotEnv() Config {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error: loading .env file failed")
		panic(err)
	}

	return loadConfigFromEnv()
}

func LoadConfig() *Config {
	var config Config
	// 从环境变量加载配置
	config = loadConfigFromEnv()

	// 如果某些配置信息未设置，则回退到加载 .env 文件
	if config.DatabaseHost == "" || config.DatabasePort == "" {
		fmt.Println("Warn: No available information in the environment variable, the .env file will be loaded by default")
		config = loadConfigFromDotEnv()
	}

	globalConfig = &config
	fmt.Println("Info Config DatabaseHost:", globalConfig.DatabaseHost)
	fmt.Println("Info Config DatabasePort:", globalConfig.DatabasePort)
	fmt.Println("Info Config DatabaseName:", globalConfig.DatabaseName)
	fmt.Println("Info Config DatabaseUser:", globalConfig.DatabaseUser)
	fmt.Println("Info Config DatabasePassword:", globalConfig.DatabasePassword)

	fmt.Println("Info Config ServerIP:", globalConfig.ServerIP)
	fmt.Println("Info Config RestApiPort:", globalConfig.RestApiPort)
	fmt.Println("Info Config RestApiPort:", globalConfig.RestApiPortSSL)
	return &config
}

func GetConfig() *Config {
	return globalConfig
}
