package handler

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
)

type ProxyServerHandler struct {
	LocalPort int
}

func (h ProxyServerHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	forwardPath := fmt.Sprintf("http://localhost:%d", h.LocalPort)
	target, err := url.Parse(forwardPath)
	if err != nil {
		http.Error(w, "invalid target", http.StatusInternalServerError)
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(target)

	r.URL.Scheme = target.Scheme
	r.URL.Host = target.Host
	r.Host = target.Host

	proxy.ServeHTTP(w, r)
}
