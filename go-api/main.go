package main

import (
	"log"
	"os"
	"time"

	"interseguro-challenge/go-api/internal/api"
	"interseguro-challenge/go-api/internal/stats"
)

func main() {
	app := api.New(api.Config{
		JWTSecret:    mustEnv("JWT_SECRET"),
		DemoUser:     mustEnv("DEMO_USER"),
		DemoPassword: mustEnv("DEMO_PASSWORD"),
		// Generous timeout: on Cloud Run the stats API may be cold-starting.
		Stats:     stats.NewClient(mustEnv("STATS_API_URL"), 15*time.Second),
		StaticDir: os.Getenv("STATIC_DIR"),
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(app.Listen(":" + port))
}

func mustEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("missing required environment variable %s", name)
	}
	return value
}
