package handler

import (
	"encoding/json"
	"net/http"
)

type HealthApiResponse struct {
	Error   bool   `json:"error"`
	Message string `json:"message"`
}

func HealthApiHandler(responseWriter http.ResponseWriter, reader *http.Request) {
	response := HealthApiResponse{
		Error:   false,
		Message: "",
	}
	responseJson, error := json.Marshal(response)
	if error != nil {
		responseWriter.WriteHeader(http.StatusInternalServerError)
	}
	responseWriter.WriteHeader(http.StatusOK)
	responseWriter.Write(responseJson)
}

