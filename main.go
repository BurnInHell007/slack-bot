package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"slack-app/analyzer"
	"slack-app/config"
	"slack-app/consumer"
	"slack-app/slackbot"
)

func main() {
	cfg := config.Load()

	bot := slackbot.New(cfg)
	consumer := consumer.New(cfg)
	analyzer := analyzer.New(cfg)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		if err := bot.Run(ctx); err != nil {
			log.Fatalf("Slack socket mode error: %v", err)
		}
	}()

	log.Println("Consumer ready, waiting for messages...")

	for {
		req, err := consumer.ReadMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				log.Println("Shutting down consumer")
				return
			}
			log.Printf("Error reading message: %v", err)
			continue
		}

		result, err := analyzer.Analyze(req)
		if err != nil {
			log.Printf("Error calling analyze endpoint: %v", err)
			continue
		}

		ts, err := bot.PostAnalysis(result)
		if err != nil {
			log.Printf("Error posting to Slack: %v", err)
			continue
		}

		log.Printf("Analysis posted to Slack channel (ts: %s)", ts)
	}
}
