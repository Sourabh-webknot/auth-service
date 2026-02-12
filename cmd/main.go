package main

import (
	"auth-service/config"
	"auth-service/internal/app"
	"context"
	"log"

	"github.com/shopspring/decimal"
)

func main() {
	ctx := context.Background()

	err := config.Init()
	if err != nil {
		log.Fatalf("config error: %s", err)
	}
	decimal.MarshalJSONWithoutQuotes = true
	app.Run(ctx)
}
