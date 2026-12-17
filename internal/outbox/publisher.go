package outbox

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ktsoator/pigeon/internal/queue"
	"github.com/ktsoator/pigeon/internal/repository"
)

const (
	pollInterval = time.Second
	retryDelay   = 5 * time.Second
)

// Run polls the outbox until shutdown or the NATS connection closes.
// Only one publisher should run against the same outbox.
func Run(ctx context.Context, repo *repository.OutboxRepository, jobs *queue.JetStream) {
	for ctx.Err() == nil && !jobs.IsClosed() {
		messageID, err := repo.NextPending(ctx)
		switch {
		case err != nil:
			log.Printf("Read outbox: %v", err)
		case messageID != "":
			err := publish(ctx, repo, jobs, messageID)
			if err == nil {
				continue
			}
			log.Printf("Update outbox for message %s: %v", messageID, err)
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(pollInterval):
		}
	}
}

func publish(ctx context.Context, repo *repository.OutboxRepository, jobs *queue.JetStream, messageID string) error {
	if err := jobs.Publish(ctx, messageID); err != nil {
		log.Printf("Publish message %s: %v", messageID, err)
		if err := repo.RetryAfter(ctx, messageID, retryDelay); err != nil {
			return fmt.Errorf("schedule retry: %w", err)
		}
		return nil
	}
	if err := repo.MarkPublished(ctx, messageID); err != nil {
		return fmt.Errorf("mark published: %w", err)
	}
	log.Printf("Outbox published msgID=%s", messageID)
	return nil
}
