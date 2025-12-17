package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"scooterwebservice/internal/services/gateway/models"

	kafka "github.com/segmentio/kafka-go"
)

type KafkaRatingProducer struct {
	writer *kafka.Writer
}

func NewKafkaRatingProducer(brokers []string, topic string) *KafkaRatingProducer {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.Hash{},
		Async:    false,
	}
	return &KafkaRatingProducer{writer: w}
}

func (p *KafkaRatingProducer) SendRating(ctx context.Context, event models.RateEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal rating event: %w", err)
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.TripID),
		Value: payload,
	})

	if err != nil {
		return fmt.Errorf("failed to write message to kafka: %w", err)
	}

	return nil
}

func (p *KafkaRatingProducer) Close() error {
	return p.writer.Close()
}
