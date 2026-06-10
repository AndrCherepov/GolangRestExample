package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"rest_example/internal/pkg/config"
)

type appConfig struct {
	Port string `env:"PORT" envDefault:"Default hello msg"`
}

func main() {
	cfg := appConfig{}

	err := config.New("config.env", &cfg)
	if err != nil {
		fmt.Printf("Error on config load: %v", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.Handle(
		"POST /api/v1/wallet",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Balance update unsupported\n"))
		}),
	)
	mux.Handle(
		"GET /api/v1/wallet/{UUID}",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			uuid := r.PathValue("UUID")
			w.Write([]byte("Balance getting unsupported. Wallet UUID is " + uuid + "\n"))
		}),
	)

	server := &http.Server{
		Addr:              "",
		Handler:           mux,
		TLSConfig:         nil,
		ReadTimeout:       1 * time.Minute,
		ReadHeaderTimeout: 1 * time.Minute,
		WriteTimeout:      1 * time.Minute,
	}

	addr := ":" + cfg.Port

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Printf("Error on port open: %v", err)
		os.Exit(1)
	}

	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		fmt.Printf("Error on serve: %v", err)
		os.Exit(1)
	}
}
