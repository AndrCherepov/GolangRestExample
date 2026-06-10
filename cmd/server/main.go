package main

import (
	"net"
	"net/http"
	"os"
	"time"

	"rest_example/internal/pkg/config"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type appConfig struct {
	Port string `env:"PORT" envDefault:"Default hello msg"`
}

func main() {
	setupLogger()

	cfg := appConfig{}

	err := config.New("config.env", &cfg)
	if err != nil {
		log.Err(err).Msg("Error on config load")
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.Handle(
		"POST /api/v1/wallet",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, err := w.Write([]byte("Balance update unsupported\n"))
			if err != nil {
				log.Err(err).Msg(r.URL.Path)
			}
		}),
	)
	mux.Handle(
		"GET /api/v1/wallet/{UUID}",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			uuid := r.PathValue("UUID")
			_, err := w.Write([]byte("Balance getting unsupported. Wallet UUID is " + uuid + "\n"))
			if err != nil {
				log.Err(err).Msg(r.URL.Path)
			}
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
		log.Err(err).Msg("Error on port open")
		os.Exit(1)
	}

	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Err(err).Msg("Error on serve")
		os.Exit(1)
	}
}

func setupLogger() {
	zerolog.TimestampFieldName = "ts"
	zerolog.MessageFieldName = "msg"
	zerolog.ErrorFieldName = "err"
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
}
