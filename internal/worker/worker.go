package worker

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"text/template"
	"time"

	"github.com/go-playground/validator/v10"

	"github.com/ktsoator/pigeon/internal/domain"
	"github.com/ktsoator/pigeon/internal/queue"
	"github.com/ktsoator/pigeon/internal/repository"
)

const (
	claimLease    = 30 * time.Second
	deliveryDelay = 3 * time.Second
	retryDelay    = 3 * time.Second
)

var messageIDValidator = validator.New()

func Run(ctx context.Context, repo *repository.MessageRepository, jobs *queue.JetStream) {
	for ctx.Err() == nil {
		delivery, err := jobs.Next(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("Pull message: %v", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
			continue
		}
		if delivery == nil {
			continue
		}
		if err := processDelivery(ctx, repo, delivery); err != nil {
			log.Printf("Process message %q: %v", delivery.MessageID, err)
		}
	}
}

func processDelivery(ctx context.Context, repo *repository.MessageRepository, delivery *queue.Delivery) error {
	if err := messageIDValidator.Var(delivery.MessageID, "uuid_rfc4122"); err != nil {
		log.Printf("Ignoring invalid message ID %q", delivery.MessageID)
		return delivery.Ack(ctx)
	}

	message, err := repo.ClaimMessage(ctx, delivery.MessageID, claimLease)
	if err != nil {
		return err
	}
	if message == nil {
		_, status, err := repo.FindMessage(ctx, delivery.MessageID)
		if err != nil && !errors.Is(err, domain.ErrMessageNotFound) {
			return err
		}
		if errors.Is(err, domain.ErrMessageNotFound) || status == domain.MessageStatusSent || status == domain.MessageStatusFailed {
			return delivery.Ack(ctx)
		}
		return delivery.RetryAfter(retryDelay)
	}

	status, deliveryErr := processMessage(ctx, *message)

	// Allow time to write back the result if shutdown canceled the delivery context.
	resultCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if deliveryErr != nil {
		if err := repo.RetryMessage(resultCtx, *message, retryDelay); err != nil {
			return errors.Join(deliveryErr, err)
		}
		return errors.Join(deliveryErr, delivery.RetryAfter(retryDelay))
	}
	if err := repo.CompleteMessage(resultCtx, *message, status); err != nil {
		return err
	}
	return delivery.Ack(resultCtx)
}

func processMessage(ctx context.Context, message domain.ClaimedMessage) (string, error) {
	body, err := render(message.Content, message.Data)
	if err != nil {
		log.Printf("Render message %s: %v", message.ID, err)
		return domain.MessageStatusFailed, nil
	}

	var delivery string
	switch message.Channel {
	case domain.ChannelSMS:
		delivery = fmt.Sprintf("[SMS] Message %s to %s: %q", message.ID, message.Recipient, body)
	case domain.ChannelEmail:
		delivery = fmt.Sprintf("[Email] Message %s to %s with subject %q: %q", message.ID, message.Recipient, message.Subject, body)
	default:
		log.Printf("[Worker] Unsupported channel %d for message %s", message.Channel, message.ID)
		return domain.MessageStatusFailed, nil
	}

	timer := time.NewTimer(deliveryDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-timer.C:
	}

	log.Print(delivery)
	return domain.MessageStatusSent, nil
}

func render(content string, data map[string]any) (string, error) {
	messageTemplate, err := template.New("message").Option("missingkey=error").Parse(content)
	if err != nil {
		return "", err
	}

	var body strings.Builder
	if err := messageTemplate.Execute(&body, data); err != nil {
		return "", err
	}
	return body.String(), nil
}
