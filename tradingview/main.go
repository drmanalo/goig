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

type Alert struct {
	Message string `json:"message"`
}

func main() {
	client := &ig.IGClient{Client: resty.New()}

	http.HandleFunc("/tradingview", func(w http.ResponseWriter, r *http.Request) {
		var alert Alert
		var err error
		var result string
		var tor ig.TradingViewOrderRequest

		if err = json.NewDecoder(r.Body).Decode(&tor); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		// Optional: separate alert message from the order struct
		alert.Message = tor.Direction

		log.Println("Received alert:", alert.Message)

		switch alert.Message {
		case "BUY":
			result, err = client.PlaceOrder(tor)
		case "SELL":
			result, err = client.CloseOrder(tor)
		default:
			http.Error(w, "unknown request", http.StatusBadRequest)
			log.Println("unknown request:", alert.Message)
			return
		}

		if err != nil {
			http.Error(w, fmt.Sprintf("order failed: %v", err), http.StatusInternalServerError)
			log.Println("order error:", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, result)
	})

	port := os.Getenv("TRADINGVIEW_PORT")
	if port == "" {
		port = "8083"
	}
	log.Println("Listening on port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
