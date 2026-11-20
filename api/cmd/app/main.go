package main

import (
	"log"

	"github.com/0sokrat0/marketplace/config"
	"github.com/0sokrat0/marketplace/internal/app"
	_ "modernc.org/sqlite"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	app.Run(cfg)
}
