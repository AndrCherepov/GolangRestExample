package main

import (
	"fmt"
	"os"

	"rest_example/internal/pkg/config"
)

type appConfig struct {
	HelloMsg string `env:"HELLO_MSG" envDefault:"Default hello msg"`
}

func main() {
	cfg := appConfig{}

	err := config.New("config.env", &cfg)
	if err != nil {
		fmt.Printf("Error on config load: %v", err)
		os.Exit(1)
	}

	fmt.Println(cfg.HelloMsg)
}
