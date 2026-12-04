package main

import (
	"github.com/joho/godotenv"
	"github.com/salahfarzin/logger"
	server "github.com/salahfarzin/proxy-server/src"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	// after .env is loaded, so LOG_LEVEL and LOG_PATH are set
	logger.Init()
	defer func() { _ = logger.Sync() }()

	server.Start()
}
