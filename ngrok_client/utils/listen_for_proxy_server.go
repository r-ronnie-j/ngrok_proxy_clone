package utils

import (
	"fmt"
	"net"
	"net/http"

	"github.com/r-ronnie-j/ngrok_server/handler"
)

func ListenForProxyServer(handler handler.ProxyServerHandler) (int, func() error, error) {
	const startPort = 4593
	const maxPort = 65535

	for port := startPort; port <= maxPort; port++ {
		addr := fmt.Sprintf(":%d", port)

		ln, err := net.Listen("tcp", addr)
		if err != nil {
			continue
		}


		return port, func() error {
			return http.Serve(ln, handler)
		}, nil
	}

	return 0,nil, fmt.Errorf("no available port found")
}
