package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
)

type RegisterHandlerResponse struct {
	Error         bool   `json:"error"`
	Message       string `json:"message"`
	ConnectionUrl string `json:"connectionUrl"`
}

func GetConnectionString(port int) (string, error) {
	remoteNgrokServer, ok := os.LookupEnv("REMOTE_NGROK_SERVER")
	if !ok {
		return "", fmt.Errorf("REMOTE_NGROK_SERVER not set")
	}

	u, err := url.Parse(remoteNgrokServer)
	if err != nil {
		return "", err
	}
	u.Path = "/register"
	q := u.Query()
	q.Set("port", strconv.Itoa(port))
	u.RawQuery = q.Encode()

	resp, err := http.Get(u.String())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("register failed: %s", resp.Status)
	}

	var result RegisterHandlerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Error {
		return "", fmt.Errorf("%s", result.Message)
	}

	return result.ConnectionUrl, nil
}
