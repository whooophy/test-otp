package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type Config struct {
	Port     string         `json:"app_port"`
	Database DatabaseConfig `json:"database"`
	OTP      OTPConfig      `json:"otp"`
}

type DatabaseConfig struct {
	Host         string `json:"host"`
	Port         int    `json:"port"`
	User         string `json:"user"`
	Password     string `json:"password"`
	DBName       string `json:"dbname"`
	SSLMode      string `json:"ssl_mode"`
	MaxIdleConns int    `json:"max_idle_conns"`
	MaxOpenConns int    `json:"max_open_conns"`
}

type OTPConfig struct {
	TimeoutMinutes int `json:"timeout_minutes"`
	CodeLength     int `json:"code_length"`
}

func (db DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		db.Host, db.Port, db.User, db.Password, db.DBName, db.SSLMode)
}

func LoadConfig(path string) *Config {
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open config file: %v", err)
	}
	defer file.Close()

	var cfg Config
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		log.Fatalf("Failed to decode config file: %v", err)
	}

	return &cfg
}
