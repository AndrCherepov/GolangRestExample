package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"time"

	"rest_example/internal/handlers"
	"rest_example/internal/pkg/config"
	"rest_example/internal/repo"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type appConfig struct {
	Port      string `env:"PORT" envDefault:"Default hello msg"`
	PgConnStr string `env:"POSTGRES_CONN_STR,required" logging:"mask"`
	PgMaxConn int32  `env:"POSTGRES_MAX_CONN,required"`
}

func main() {
	setupLogger()

	cfg := appConfig{}

	err := config.New("config.env", &cfg)
	if err != nil {
		log.Err(err).Msg("Error on config load")
		os.Exit(1)
	}

	repoInstance, err := repo.New(context.Background(), cfg.PgConnStr, cfg.PgMaxConn)
	if err != nil {
		log.Err(err).Msg("Error on repo creation")
		os.Exit(1)
	}

	handler := handlers.NewWalletHandler(repoInstance)

	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/wallet", handlers.WrapJSONRequest(handler.UpdateWalletBalance))
	mux.Handle("GET /api/v1/wallet/{UUID}", handlers.WrapJSONRequest(handler.GetWalletBalance))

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
