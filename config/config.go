package config

import (
	"os"
)

type Config struct {
	MysqlRootPassword string
	MysqlDatabase string
	MysqlUser string
	MysqlPassword string
	DBHost string
}

// Cách viết chuyên nghiệp: Trả về con trỏ và không dùng "this"
func LoadConfig() *Config {
    return &Config{
        MysqlRootPassword: os.Getenv("MYSQL_ROOT_PASSWORD"),
        MysqlDatabase:     os.Getenv("MYSQL_DATABASE"),
        MysqlUser:         os.Getenv("MYSQL_USER"),
        MysqlPassword:     os.Getenv("MYSQL_PASSWORD"),
        DBHost:            os.Getenv("DB_HOST"),
    }
}