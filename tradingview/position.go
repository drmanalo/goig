package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"lekat.uk/goig/internal/ig"
)

// *ig.IGClient implements broker
type broker interface {
	OpenPosition(ig.OpenPositionRequest) (ig.DealConfirmation, error)
	ClosePosition(ig.ClosePositionRequest) (ig.DealConfirmation, error)
	Positions() (ig.PositionResponse, error)
}

// positionRequest is the JSON body of POST /tradingview.
//
//	{"secret": "...", "action": "open", "epic": "CS.D.GBPUSD.MINI.IP", "direction": "BUY",
//	 "size": 1, "currency": "GBP", "stopDistance": 20, "limitDistance": 40}
//	{"secret": "...", "action": "close", "dealId": "DIAAAA...", "direction": "SELL", "size": 1}
//	{"secret": "...", "action": "positions"}
type positionRequest struct {
	Secret        string  `json:"secret"`
	Action        string  `json:"action"` // open, close or positions
	Currency      string  `json:"currency"`
	DealId        string  `json:"dealId"`
	Direction     string  `json:"direction"` // BUY or SELL; to close, the opposite of the position's
	Epic          string  `json:"epic"`
	Expiry        string  `json:"expiry"`
	LimitDistance int     `json:"limitDistance"`
	Size          float64 `json:"size"`
	StopDistance  int     `json:"stopDistance"`
}

var errBadSecret = errors.New("bad secret")

func parsePositionRequest(body []byte, secret string) (positionRequest, error) {
	var r positionRequest
	if err := json.Unmarshal(body, &r); err != nil {
		return r, errors.New("not a valid request: " + err.Error())
	}
	if secret == "" || subtle.ConstantTimeCompare([]byte(r.Secret), []byte(secret)) != 1 {
		return r, errBadSecret
	}
	r.Secret = ""
	r.Action = strings.ToLower(strings.TrimSpace(r.Action))
	r.Direction = strings.ToUpper(strings.TrimSpace(r.Direction))
	if r.Currency == "" {
		r.Currency = "GBP"
	}

	badDirection := r.Direction != "BUY" && r.Direction != "SELL"
	switch r.Action {
	case "open":
		switch {
		case r.Epic == "":
			return r, errors.New("open needs an epic")
		case badDirection:
			return r, errors.New("direction must be BUY or SELL")
		case r.Size <= 0:
			return r, errors.New("size must be positive")
		case r.StopDistance < 0 || r.LimitDistance < 0:
			return r, errors.New("stopDistance and limitDistance cannot be negative")
		}
	case "close":
		switch {
		case r.DealId == "":
			return r, errors.New("close needs a dealId")
		case badDirection:
			return r, errors.New("direction must be BUY or SELL")
		case r.Size <= 0:
			return r, errors.New("size must be positive")
		}
	case "positions":
	default:
		return r, fmt.Errorf("unknown action %q: use open, close or positions", r.Action)
	}
	return r, nil
}

// handlePosition opens or closes a position, or lists them, and answers with IG's verdict.
func handlePosition(ctx *gin.Context, body []byte, secret string, dryRun bool, b broker) {
	r, err := parsePositionRequest(body, secret)
	switch {
	case errors.Is(err, errBadSecret):
		slog.Warn("rejected request", "reason", err)
		ctx.String(http.StatusUnauthorized, err.Error())
		return
	case err != nil:
		slog.Warn("rejected request", "reason", err)
		ctx.String(http.StatusBadRequest, err.Error())
		return
	}

	if r.Action == "positions" {
		positions, err := b.Positions()
		if err != nil {
			slog.Error("positions failed", "err", err)
			ctx.String(http.StatusBadGateway, err.Error())
			return
		}
		ctx.JSON(http.StatusOK, positions)
		return
	}

	var desc string
	if r.Action == "open" {
		desc = fmt.Sprintf("open %s %g %s stop %d limit %d", r.Direction, r.Size, r.Epic, r.StopDistance, r.LimitDistance)
	} else {
		desc = fmt.Sprintf("close %s %s %g", r.DealId, r.Direction, r.Size)
	}
	if dryRun {
		slog.Info("[DRY RUN] would " + desc)
		ctx.JSON(http.StatusOK, gin.H{"dry_run": true, "would": desc})
		return
	}

	var dc ig.DealConfirmation
	if r.Action == "open" {
		dc, err = b.OpenPosition(ig.OpenPositionRequest{
			CurrencyCode: r.Currency, Direction: r.Direction, Epic: r.Epic, Expiry: r.Expiry,
			LimitDistance: r.LimitDistance, Size: r.Size, StopDistance: r.StopDistance,
		})
	} else {
		dc, err = b.ClosePosition(ig.ClosePositionRequest{DealId: r.DealId, Direction: r.Direction, Size: r.Size})
	}
	switch {
	case err != nil:
		slog.Error("failed "+desc, "err", err)
		ctx.String(http.StatusBadGateway, err.Error())
	case dc.DealStatus == "ACCEPTED":
		slog.Info("done "+desc, "dealId", dc.DealId)
		ctx.JSON(http.StatusOK, dc)
	default:
		slog.Error("rejected "+desc, "reason", dc.Reason)
		ctx.JSON(http.StatusUnprocessableEntity, dc)
	}
}
