package proxy

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

func CreateAndConfigureProxy(targetURL *url.URL, serviceName string, pathPrefix string) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)

		req.Host = targetURL.Host

		req.URL.Path = strings.TrimPrefix(req.URL.Path, pathPrefix)
		req.URL.RawPath = strings.TrimPrefix(req.URL.RawPath, pathPrefix)

		req.URL.RawQuery = req.URL.RawQuery

		log.Printf("Forwarding request to %s: %s%s%s (original path: %s)",
			serviceName, req.URL.Host, req.URL.Path, req.URL.RawQuery, req.URL.Path)
	}

	proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
		log.Printf("Proxy error for %s (%s %s): %v", serviceName, req.Method, req.URL.Path, err)
		http.Error(rw, fmt.Sprintf("Unable to connect to %s backend service", serviceName), http.StatusBadGateway)
	}

	proxy.Transport = &http.Transport{
		ResponseHeaderTimeout: 10 * time.Second,
	}

	return proxy
}
