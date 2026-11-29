package server

import (
	"context"
	"fmt"
	"net"
	"sync"

	"github.com/romeritomendes/mini-redis/services"
	"github.com/romeritomendes/mini-redis/store"
)

func NewServer(ctx context.Context, db *store.Entity) error {
	conn, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		return err
	}
	defer conn.Close()

	fmt.Println("Server running and Listen on Port 6379")

	var wg sync.WaitGroup
	go func() {
		for {
			client, err := conn.Accept()
			if err != nil {
				return
			}

			fmt.Println("- New connection Accepted!")
			wg.Add(1)
			go services.HandleClient(ctx, client, db)
		}
	}()

	<-ctx.Done()
	return nil
}
