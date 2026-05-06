package server

import "os"

const defaultPort = "7540"

func port() string {
	// Если порт передан через окружение, используем его вместо значения по умолчанию.
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		return envPort
	}
	return defaultPort
}
