package config

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"

	_ "github.com/lib/pq"
	"gopkg.in/yaml.v3"
)

var DB *sql.DB

// DBConfig holds database connection info. Fields can be set in config/config.yaml
type DBConfig struct {
	Host    string `yaml:"host"`
	Port    string `yaml:"port"`
	User    string `yaml:"user"`
	Pass    string `yaml:"password"`
	Name    string `yaml:"dbname"`
	SSLMode string `yaml:"sslmode"`
}

// ConnectDB tries to load DB config from config/config.yaml. If the file
// is not present, it will fall back to environment variables. If neither
// provide required fields, the function will log.Fatal with instructions.
func ConnectDB() {
	cfg := DBConfig{
		Host:    "localhost",
		Port:    "5432",
		SSLMode: "disable",
	}

	// prefer config file
	if data, err := ioutil.ReadFile("config/config.yaml"); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			log.Fatal("Failed to parse config/config.yaml:", err)
		}
	} else {
		// fallback to environment variables
		if v := os.Getenv("DB_HOST"); v != "" {
			cfg.Host = v
		}
		if v := os.Getenv("DB_PORT"); v != "" {
			cfg.Port = v
		}
		if v := os.Getenv("DB_USER"); v != "" {
			cfg.User = v
		}
		if v := os.Getenv("DB_PASS"); v != "" {
			cfg.Pass = v
		}
		if v := os.Getenv("DB_NAME"); v != "" {
			cfg.Name = v
		}
		if v := os.Getenv("DB_SSLMODE"); v != "" {
			cfg.SSLMode = v
		}
	}

	// basic validation
	if cfg.User == "" || cfg.Name == "" {
		log.Fatal("Database configuration incomplete. Provide config/config.yaml or set environment variables: DB_USER, DB_NAME (and DB_PASS if required)")
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Pass, cfg.Name, cfg.SSLMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Open DB error:", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("Ping DB error:", err)
	}

	DB = db
	log.Println("PostgreSQL connected")
}
