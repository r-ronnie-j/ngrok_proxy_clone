package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/r-ronnie-j/ngrok_client/database"
)

type RegisterHandlerFailure struct {
	Error   bool   `json:"error"`
	Message string `json:"message"`
}

type RegisterHandlerResponse struct {
	Error         bool   `json:"error"`
	Message       string `json:"message"`
	ConnectionUrl string `json:"connectionUrl"`
}

func sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(RegisterHandlerFailure{
		Error:   true,
		Message: message,
	})
}

func sendSuccess(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	clientUUID, err := uuid.NewRandom()
	if err != nil {
		log.Printf("Failed to generate UUID: %v", err)
		sendError(w, "Failed to generate unique id", http.StatusInternalServerError)
		return
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		log.Printf("Failed to extract IP from %s: %v", r.RemoteAddr, err)
		sendError(w, "Could not extract the IP address from the request", http.StatusBadRequest)
		return
	}

	portStr := r.URL.Query().Get("port")

	port := 80
	if portStr != "" {
		p, err := strconv.Atoi(portStr)
		if err != nil || p < 1 || p > 65535 {
			sendError(w, "invalid port", http.StatusBadRequest)
			return
		}
		port = p
	}

	ctx := context.TODO()
	tx, err := database.Db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("Failed to begin transaction: %v", err)
		sendError(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO connections (client_address, server_uuid,port) VALUES (?, ?, ?)`,
		host, clientUUID.String(), port,
	)
	if err != nil {
		log.Printf("Failed to insert connection: %v", err)
		sendError(w, "Failed to save to database", http.StatusInternalServerError)
		return
	}

	if err = tx.Commit(); err != nil {
		log.Printf("Failed to commit transaction: %v", err)
		sendError(w, "Failed to save to database", http.StatusInternalServerError)
		return
	}

	response := RegisterHandlerResponse{
		Error:         false,
		Message:       "Connection registered successfully",
		ConnectionUrl: fmt.Sprintf("http://localhost:8080/respond/%s", clientUUID.String()),
	}
	sendSuccess(w, response)
}
