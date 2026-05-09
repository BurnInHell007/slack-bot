package consumer

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"

	"slack-app/config"
	"slack-app/models"
)

type Consumer struct {
	reader *kafka.Reader
}

func New(cfg *config.Config) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{cfg.KafkaBrokers},
		Topic:     cfg.KafkaTopic,
		GroupID:   cfg.KafkaGroupID,
		MinBytes:  10,
		MaxBytes:  10e6,
		MaxWait:   1 * time.Second,
		StartOffset: kafka.FirstOffset,
	})

	return &Consumer{reader: reader}
}

func (c *Consumer) ReadMessage(ctx context.Context) (*models.AnalyzeRequest, error) {
	msg, err := c.reader.ReadMessage(ctx)
	if err != nil {
		return nil, err
	}

	var req models.AnalyzeRequest
	if err := json.Unmarshal(msg.Value, &req); err != nil {
		return nil, err
	}

	log.Printf("Received message: prompt=%q", req.Prompt)
	return &req, nil
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
