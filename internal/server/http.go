package server

import (
	"net/http"
	"time"
)

func New(handler http.Handler, prot string) *http.Server {
	return &http.Server{
		Addr:         ":" + prot,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}
