package platform

import (
	"fmt"
	"net/http"
	"time"
)

func NewHTTPServer(c HTTPConfig, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf(":%d", c.Port),
		Handler:           h,
		ReadHeaderTimeout: time.Duration(c.ReadHeaderTimeout) * time.Second,
		ReadTimeout:       time.Duration(c.ReadTimeout) * time.Second,
		WriteTimeout:      time.Duration(c.WriteTimeout) * time.Second,
		IdleTimeout:       time.Duration(c.IdleTimeout) * time.Second,
	}
}
