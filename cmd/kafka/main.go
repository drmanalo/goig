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

// reader is what run needs from *kafka.Reader.
type reader interface {
	ReadMessage(context.Context) (kafka.Message, error)
}

// executor is what run needs from *ig.IGClient.
type executor interface {
	ExecuteSignal(ig.TradeSignal) (string, error)
}

// settings reads the Kafka connection settings, with their defaults.
func settings(getenv func(string) string) (brokers, topic, groupID string) {
	get := func(key, def string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return def
	}
	return get("KAFKA_BOOTSTRAP_SERVERS", "localhost:9092"),
		get("KAFKA_TOPIC", "trade-signals"),
		get("KAFKA_GROUP_ID", "goig-executor")
}

// run executes every signal read from r until ctx is cancelled.
// A read error, a malformed message or a failed order is logged and moves on.
func run(ctx context.Context, r reader, ex executor) {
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

		result, err := ex.ExecuteSignal(sig)
		if err != nil {
			log.Printf("order failed | %s %s | %v", sig.Action, sig.Instrument, err)
			continue
		}

		log.Printf("order placed | %s %s | %s", sig.Action, sig.Instrument, result)
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file, using environment")
	}
	brokers, topic, groupID := settings(os.Getenv)

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{brokers},
		Topic:   topic,
		GroupID: groupID,
	})
	defer r.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	log.Printf("subscribed | topic=%s broker=%s group=%s", topic, brokers, groupID)
	run(ctx, r, ig.New())
}
