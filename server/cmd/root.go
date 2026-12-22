package cmd

import (
	"SeeAll/internal/database"
	"SeeAll/internal/metrics"
	"SeeAll/internal/server"
)

func Execute() {

	loadEnv()
	validateEnv()

	runtime := buildRuntime()
	database.InitializeDB()
	database.StartCleanup()
	metrics.StartFlusher()
	go startPrewarm()

	server.Start(runtime)
}
