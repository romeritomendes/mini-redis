package services

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/romeritomendes/mini-redis/store"
)

type Client struct {
	db *store.Entity
}

func newClient(db *store.Entity) *Client {
	return &Client{
		db,
	}
}

func HandleClient(ctx context.Context, conn net.Conn, db *store.Entity) {
	defer conn.Close()

	done := make(chan struct{})
	defer close(done)

	go func() {
		select {
		case <-ctx.Done():
			conn.Write([]byte("Bye\r\n"))
			conn.SetDeadline(time.Now())
		case <-done:
		}
	}()

	client := newClient(db)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		ln := scanner.Text()
		// fmt.Println(ln)
		resp := client.Execute(ln)

		fmt.Printf("%s :: %s", ln, resp)
		conn.Write([]byte(resp))
	}
}

func (cl *Client) Execute(commands string) string {
	parts := strings.Fields(strings.TrimSpace(commands))

	if len(parts) < 1 {
		return "NOK\r\n"
	}

	switch strings.ToUpper(parts[0]) {
	case "PING":
		return cl.db.PING()

	case "SET":
		if ok := cl.db.Set(parts[1], parts[2]); !ok {
			return "NOK\r\n"
		}
		return "OK\r\n"

	case "GET":
		valeu, ok := cl.db.Get(parts[1])
		if !ok {
			return "NOK\r\n"
		}
		return fmt.Sprintf("%s\r\n", valeu)

	case "DEL":
		if ok := cl.db.Del(parts[1]); !ok {
			return "NOK\r\n"
		}

		return "OK\r\n"

	default:
		return "NOK\r\n"
	}
}
