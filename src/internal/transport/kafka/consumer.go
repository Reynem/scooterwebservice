package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/segmentio/kafka-go"
)

type Handler[T any] interface {
	Handle(ctx context.Context, event T) error
}

type Consumer[T any] struct {
	reader  *kafka.Reader
	handler Handler[T]
}

func NewConsumer[T any](brokers []string, groupID string, topic string, handler Handler[T]) *Consumer[T] {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		GroupID:  groupID,
		Topic:    topic,
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})

	return &Consumer[T]{
		reader:  reader,
		handler: handler,
	}
}

func (c *Consumer[T]) Run(ctx context.Context) error {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}

			return err
		}

		var event T
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			return fmt.Errorf("kafka unmarshal error: %v", err)
		}

		if err := c.handler.Handle(ctx, event); err != nil {
			return fmt.Errorf("kafka handler error: %v", err)
		}
	}
}
