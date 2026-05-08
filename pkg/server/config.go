package server

import "os"

const defaultPort = "7540"
const defaultDBFile = "scheduler.db"

type Config struct {
	Port     string
	DBFile   string
	Password string
}

func LoadConfig() Config {
	cfg := Config{
		Port:   defaultPort,
		DBFile: defaultDBFile,
	}

	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		cfg.Port = envPort
	}
	if envDBFile := os.Getenv("TODO_DBFILE"); envDBFile != "" {
		cfg.DBFile = envDBFile
	}
	cfg.Password = os.Getenv("TODO_PASSWORD")

	return cfg
}
