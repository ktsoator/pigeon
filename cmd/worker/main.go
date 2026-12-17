package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ktsoator/pigeon/internal/queue"
	"github.com/ktsoator/pigeon/internal/repository"
	"github.com/ktsoator/pigeon/internal/startup"
	"github.com/ktsoator/pigeon/internal/worker"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, db, closeDB, err := startup.OpenPostgres(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer closeDB()

	jobs, err := queue.Open(ctx, cfg.NATSURL)
	if err != nil {
		log.Fatal(err)
	}
	defer jobs.Close()

	messageRepo := repository.NewMessageRepository(db)
	log.Print("Worker started")
	worker.Run(ctx, messageRepo, jobs)
}
