package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"lekat.uk/goig/internal/ig"
)

// fakeReader hands out its queue in order, then cancels the run and reports the context's error,
// as *kafka.Reader does on shutdown.
type fakeReader struct {
	queue  []any // kafka.Message or error
	cancel context.CancelFunc
}

func (f *fakeReader) ReadMessage(ctx context.Context) (kafka.Message, error) {
	if len(f.queue) == 0 {
		f.cancel()
		return kafka.Message{}, ctx.Err()
	}
	next := f.queue[0]
	f.queue = f.queue[1:]
	if err, ok := next.(error); ok {
		return kafka.Message{}, err
	}
	return next.(kafka.Message), nil
}

type fakeExecutor struct {
	got  []ig.TradeSignal
	fail map[string]bool // instrument -> order fails
}

func (f *fakeExecutor) ExecuteSignal(sig ig.TradeSignal) (string, error) {
	f.got = append(f.got, sig)
	if f.fail[sig.Instrument] {
		return "", errors.New("rejected")
	}
	return `{"dealReference":"REF"}`, nil
}

func msg(offset int64, value string) kafka.Message {
	return kafka.Message{Offset: offset, Value: []byte(value)}
}

// runQueue runs the loop over queue and fails the test if it does not return once the queue is empty.
func runQueue(t *testing.T, ex *fakeExecutor, queue ...any) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		run(ctx, &fakeReader{queue: queue, cancel: cancel}, ex)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("run did not stop after the context was cancelled")
	}
}

func TestSettingsDefaults(t *testing.T) {
	brokers, topic, group := settings(func(string) string { return "" })
	assert.Equal(t, []string{"localhost:9092", "trade-signals", "goig-executor"}, []string{brokers, topic, group})
}

func TestSettingsFromEnvironment(t *testing.T) {
	env := map[string]string{"KAFKA_BOOTSTRAP_SERVERS": "kafka:29092", "KAFKA_TOPIC": "signals", "KAFKA_GROUP_ID": "g1"}
	brokers, topic, group := settings(func(k string) string { return env[k] })
	assert.Equal(t, []string{"kafka:29092", "signals", "g1"}, []string{brokers, topic, group})
}

func TestRunExecutesEachSignal(t *testing.T) {
	ex := &fakeExecutor{}
	runQueue(t, ex,
		msg(1, `{"action":"BUY","instrument":"GBP_USD","units":2,"price":1.3,"stopLoss":1.29,"strategy":"s1"}`),
		msg(2, `{"action":"SELL","instrument":"EUR_USD","units":1,"price":1.1}`),
	)
	require.Len(t, ex.got, 2)
	sl := 1.29
	assert.Equal(t, ig.TradeSignal{Action: "BUY", Instrument: "GBP_USD", Units: 2, Price: 1.3, StopLoss: &sl, Strategy: "s1"}, ex.got[0])
	assert.Equal(t, "SELL", ex.got[1].Action)
	assert.Nil(t, ex.got[1].StopLoss)
}

func TestRunSkipsMalformedMessages(t *testing.T) {
	ex := &fakeExecutor{}
	runQueue(t, ex,
		msg(1, `not json`),
		msg(2, `{"action":"BUY","instrument":"GBP_USD","units":1}`),
	)
	require.Len(t, ex.got, 1)
	assert.Equal(t, "GBP_USD", ex.got[0].Instrument)
}

func TestRunKeepsGoingAfterAReadErrorOrAFailedOrder(t *testing.T) {
	ex := &fakeExecutor{fail: map[string]bool{"XAU_USD": true}}
	runQueue(t, ex,
		errors.New("broker unavailable"),
		msg(1, `{"action":"BUY","instrument":"XAU_USD","units":1}`),
		msg(2, `{"action":"BUY","instrument":"GBP_USD","units":1}`),
	)
	require.Len(t, ex.got, 2)
	assert.Equal(t, []string{"XAU_USD", "GBP_USD"}, []string{ex.got[0].Instrument, ex.got[1].Instrument})
}

func TestRunStopsWhenCancelled(t *testing.T) {
	ex := &fakeExecutor{}
	runQueue(t, ex) // empty queue: the first read cancels
	assert.Empty(t, ex.got)
}
