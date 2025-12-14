package handler

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/r-ronnie-j/ngrok_client/database"
	"github.com/r-ronnie-j/ngrok_client/database/schema"
)

const PathPrefix = "/respond/"

func RespondToConnectionHandler(w http.ResponseWriter, r *http.Request) {
	requestPath := strings.TrimPrefix(r.URL.Path, PathPrefix)
	requestPath = strings.Trim(requestPath, "/")

	if requestPath == "" {
		http.Error(w, "path is empty", http.StatusBadRequest)
		return
	}

	parts := strings.Split(requestPath, "/")
	uuid := parts[0]

	if uuid == "" {
		http.Error(w, "invalid uuid", http.StatusBadRequest)
		return
	}

	var connection schema.Connection
	err := database.Db.QueryRowContext(
		r.Context(),
		`SELECT id, client_address, server_uuid, port
         FROM connections
         WHERE server_uuid = ?`,
		uuid,
	).Scan(
		&connection.Id,
		&connection.ClientAddress,
		&connection.ServerUuid,
		&connection.Port,
	)

	if err == sql.ErrNoRows {
		http.Error(w, "connection not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	forwardPath := ""
	if len(parts) > 1 {
		forwardPath = "/" + strings.Join(parts[1:], "/")
	}

	targetURL := fmt.Sprintf("http://%s:%d", connection.ClientAddress, connection.Port)
	fmt.Printf("The targetUrl is %s ", targetURL)

	target, err := url.Parse(targetURL)
	if err != nil {
		http.Error(w, "invalid target", http.StatusInternalServerError)
		return
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	r.URL.Scheme = target.Scheme
	r.URL.Host = target.Host
	r.URL.Path = forwardPath
	r.Host = target.Host

	proxy.ServeHTTP(w, r)
}
