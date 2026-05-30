package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/segmentio/kafka-go"
	"lekat.uk/goig/internal/ig"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file, using environment")
	}

	brokers := os.Getenv("KAFKA_BOOTSTRAP_SERVERS")
	if brokers == "" {
		brokers = "localhost:9092"
	}
	topic := os.Getenv("KAFKA_TOPIC")
	if topic == "" {
		topic = "trade-signals"
	}
	groupID := os.Getenv("KAFKA_GROUP_ID")
	if groupID == "" {
		groupID = "goig-executor"
	}

	client := ig.New()

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{brokers},
		Topic:   topic,
		GroupID: groupID,
	})
	defer r.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	log.Printf("subscribed | topic=%s broker=%s group=%s", topic, brokers, groupID)

	for {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				log.Println("shutting down")
				return
			}
			log.Println("kafka read error:", err)
			continue
		}

		var sig ig.TradeSignal
		if err := json.Unmarshal(m.Value, &sig); err != nil {
			log.Printf("skip malformed signal at offset %d: %v", m.Offset, err)
			continue
		}

		log.Printf("signal received | %s %s | strategy=%s price=%.5f", sig.Action, sig.Instrument, sig.Strategy, sig.Price)

		result, err := client.ExecuteSignal(sig)
		if err != nil {
			log.Printf("order failed | %s %s | %v", sig.Action, sig.Instrument, err)
			continue
		}

		log.Printf("order placed | %s %s | %s", sig.Action, sig.Instrument, result)
	}
}
