package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/romeritomendes/mini-redis/server"
	"github.com/romeritomendes/mini-redis/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db := store.NewEntity()

	if err := server.NewServer(ctx, db); err != nil {
		log.Fatalln(err)
	}
}
