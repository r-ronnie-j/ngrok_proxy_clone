package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ApiResponse struct {
	Error   bool
	Message string
	Time    time.Time
}

func main() {
	http.HandleFunc("/home", func(responseWriter http.ResponseWriter, reader *http.Request) {
		response := ApiResponse{
			Error:   false,
			Message: "Request reached at time ",
			Time:    time.Now(),
		}
		responseJson, error := json.Marshal(response)
		if error != nil {
			responseWriter.WriteHeader(http.StatusInternalServerError)
		}
		responseWriter.WriteHeader(http.StatusOK)
		responseWriter.Write(responseJson)
	})
	fmt.Println("Listening to port 4000")
	http.ListenAndServe("0.0.0.0:4000", nil)

}
