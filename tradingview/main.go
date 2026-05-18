package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"lekat.uk/goig/internal/ig"
)

const (
	CLOSE     = "close"
	OPEN      = "open"
	POSITIONS = "positions"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("unable to read .env file", err)
		os.Exit(1)
	}
	client := ig.New()

	g := gin.Default()
	g.POST("/tradingview", func(ctx *gin.Context) {
		var tor ig.TradingViewOrderRequest
		if err := ctx.ShouldBindJSON(&tor); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
			return
		}

		switch tor.Action {
		case OPEN:
			result, err := client.PlaceOrder(tor)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			log.Println("order placed:", result)
			ctx.String(http.StatusOK, result)

		case CLOSE:
			result, err := client.CloseOrder(tor)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			log.Println("order closed:", result)
			ctx.String(http.StatusOK, result)

		case POSITIONS:
			positions, err := client.Positions()
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(http.StatusOK, positions)

		default:
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "unknown action: " + tor.Action})
		}
	})

	port := os.Getenv("TRADINGVIEW_PORT")
	if port == "" {
		port = "8000"
	}
	log.Println("Listening on port", port)
	g.Run(":" + port)
}
