package main

import (
	"log"
	"net/http"
	"os"

	shop "example.com/go-testing-evolution"
)

func serverPort() string {
	port := os.Getenv("PORT")

	if port == "" {
		return "8080"
	}

	return port
}

func serverAddress(port string) string {
	return ":" + port
}

func configuredHealthHandler() http.Handler {
	if os.Getenv("HEALTH_FAIL") == "true" {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				http.Error(
					w,
					"simulated unhealthy deployment",
					http.StatusServiceUnavailable,
				)
			},
		)
	}

	return shop.HealthHandler()
}

func main() {
	port := serverPort()
	handler := configuredHealthHandler()

	log.Printf("Health server listening on :%s", port)

	log.Fatal(
		http.ListenAndServe(serverAddress(port), handler),
	)
}
