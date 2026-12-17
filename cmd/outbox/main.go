package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ktsoator/pigeon/internal/outbox"
	"github.com/ktsoator/pigeon/internal/queue"
	"github.com/ktsoator/pigeon/internal/repository"
	"github.com/ktsoator/pigeon/internal/startup"
)

const reconnectDelay = 3 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, db, closeDB, err := startup.OpenPostgres(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer closeDB()

	repo := repository.NewOutboxRepository(db)
	for ctx.Err() == nil {
		jobs, err := queue.Open(ctx, cfg.NATSURL)
		if err != nil {
			log.Printf("Open outbox queue: %v", err)
		} else {
			log.Print("Outbox publisher started")
			outbox.Run(ctx, repo, jobs)
			jobs.Close()
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(reconnectDelay):
		}
	}
}
