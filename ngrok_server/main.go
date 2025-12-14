package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/r-ronnie-j/ngrok_client/database"
	"github.com/r-ronnie-j/ngrok_client/handler"
)

func main() {
	godotenv.Load()

	database.InitializeDatabase()

	http.HandleFunc("/health", handler.HealthApiHandler)
	http.HandleFunc("/register", handler.RegisterHandler)
	http.HandleFunc("/respond/", handler.RespondToConnectionHandler)
	log.Println("Listening to the port 8080")
	http.ListenAndServe("0.0.0.0:8080", nil)
}
