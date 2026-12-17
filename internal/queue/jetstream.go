package queue

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	streamName   = "MSGMATE_MESSAGES"
	subject      = "msgmate.messages"
	consumerName = "msgmate-worker"
)

type JetStream struct {
	conn     *nats.Conn
	client   jetstream.JetStream
	consumer jetstream.Consumer
}

type Delivery struct {
	MessageID string
	message   jetstream.Msg
}

func Open(ctx context.Context, url string) (*JetStream, error) {
	if url == "" {
		url = nats.DefaultURL
	}
	conn, err := nats.Connect(url, nats.Timeout(3*time.Second))
	if err != nil {
		return nil, fmt.Errorf("connect to NATS: %w", err)
	}
	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("create JetStream client: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	stream, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:      streamName,
		Subjects:  []string{subject},
		Storage:   jetstream.FileStorage,
		Retention: jetstream.WorkQueuePolicy,
	})
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("set up message stream: %w", err)
	}

	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Durable:       consumerName,
		FilterSubject: subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       30 * time.Second,
	})
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("set up message consumer: %w", err)
	}

	return &JetStream{conn: conn, client: js, consumer: consumer}, nil
}

func (q *JetStream) Close() {
	q.conn.Close()
}

func (q *JetStream) IsClosed() bool {
	return q.conn.IsClosed()
}

func (q *JetStream) Publish(ctx context.Context, messageID string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := q.client.Publish(ctx, subject, []byte(messageID), jetstream.WithMsgID(messageID))
	return err
}

// Next waits for one delivery. An empty pull returns nil, nil.
func (q *JetStream) Next(ctx context.Context) (*Delivery, error) {
	message, err := q.consumer.Next(jetstream.FetchContext(ctx))
	if errors.Is(err, nats.ErrTimeout) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Delivery{MessageID: string(message.Data()), message: message}, nil
}

func (d *Delivery) Ack(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return d.message.DoubleAck(ctx)
}

func (d *Delivery) RetryAfter(delay time.Duration) error {
	return d.message.NakWithDelay(delay)
}
