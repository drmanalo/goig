package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-resty/resty/v2"
	"lekat.uk/goig/internal/ig"
)

const (
	CLOSE     = "close"
	OPEN      = "open"
	POSITIONS = "positions"
)

func main() {
	client := &ig.IGClient{Client: resty.New()}

	http.HandleFunc("/tradingview", func(w http.ResponseWriter, r *http.Request) {
		var err error
		var positions ig.PositionResponse
		var result string
		var tor ig.TradingViewOrderRequest

		if err = json.NewDecoder(r.Body).Decode(&tor); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		switch tor.Action {
		case OPEN:
			result, err = client.PlaceOrder(tor)
		case CLOSE:
			result, err = client.CloseOrder(tor)
		case POSITIONS:
			positions, err = client.Positions()
		default:
			http.Error(w, "unknown action", http.StatusBadRequest)
			return
		}

		if err != nil {
			http.Error(w, fmt.Sprintf("order failed: %v", err), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		switch tor.Action {
		case OPEN, CLOSE:
			log.Println(result)
			fmt.Fprint(w, result)
		case POSITIONS:
			err = json.NewEncoder(w).Encode(positions)
			if err != nil {
				http.Error(w, "failed to encode positions", http.StatusInternalServerError)
			}
		default:
			fmt.Fprint(w, "unknown action")
		}
	})

	port := os.Getenv("TRADINGVIEW_PORT")
	if port == "" {
		port = "8083"
	}
	log.Println("Listening on port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
