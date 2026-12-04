package main

import (
	"io"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"lekat.uk/goig/internal/ig"
	"lekat.uk/goig/internal/straddle"
)

// placer places a straddle alert's orders; *straddle.Placer satisfies it.
type placer interface {
	Place(*straddle.PineAlert) error
}

// guard turns away callers outside ALLOWED_IPS and reads the body (at most 16 KiB) into "body".
func guard(cfg straddle.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if len(cfg.AllowedIPs) > 0 && !slices.Contains(cfg.AllowedIPs, ctx.ClientIP()) {
			slog.Warn("rejected caller", "client", ctx.ClientIP(), "path", ctx.FullPath())
			ctx.String(http.StatusForbidden, "forbidden")
			ctx.Abort()
			return
		}
		body, err := io.ReadAll(io.LimitReader(ctx.Request.Body, 16*1024))
		if err != nil {
			ctx.String(http.StatusBadRequest, "unreadable body")
			ctx.Abort()
			return
		}
		ctx.Set("body", body)
	}
}

func newRouter(cfg straddle.Config, p placer, b broker) *gin.Engine {
	g := gin.New()
	g.Use(gin.Recovery())
	// ClientIP is the address in the ingress's header or the socket's when empty
	g.TrustedPlatform = cfg.ClientIPHeader
	g.SetTrustedProxies(nil)

	// Open or close one position, or list them.
	g.POST("/tradingview", guard(cfg), func(ctx *gin.Context) {
		handlePosition(ctx, ctx.MustGet("body").([]byte), cfg.Secret, cfg.DryRun, b)
	})

	// The morning straddle: a buy stop and a sell stop from a straddle.pine alert.
	g.POST("/straddle", guard(cfg), func(ctx *gin.Context) {
		alert, err := straddle.ParseAlert(ctx.MustGet("body").([]byte), cfg.Secret)
		switch {
		case err == straddle.ErrBadSecret:
			slog.Warn("rejected alert", "reason", err)
			ctx.String(http.StatusUnauthorized, err.Error())
			return
		case err != nil:
			slog.Warn("rejected alert", "reason", err)
			ctx.String(http.StatusBadRequest, err.Error())
			return
		case alert.Action != straddle.ActionOpen:
			ctx.String(http.StatusOK, "ignored")
			return
		}
		slog.Info("alert", "client", ctx.ClientIP(), "day", alert.Day, "symbol", alert.Symbol, "expire", ig.GoodTillDate(alert.Expire))
		// TradingView gives up on a webhook after a few seconds, so answer first and place after.
		go func() {
			if err := p.Place(alert); err != nil {
				slog.Error("place failed", "day", alert.Day, "err", err)
			}
		}()
		ctx.String(http.StatusOK, "accepted")
	})

	g.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"dry_run": cfg.DryRun})
	})
	return g
}

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Info("no .env file, using the environment")
	}
	cfg, err := straddle.Load(os.LookupEnv)
	if err != nil {
		slog.Error("bad configuration", "err", err)
		os.Exit(1)
	}
	gin.SetMode(gin.ReleaseMode)

	client := ig.New() // one IG session for both routes
	p := straddle.NewPlacer(cfg, client, time.Now)
	slog.Info("listening", "port", cfg.Port, "epics", cfg.Epics, "dry_run", cfg.DryRun)
	if err := newRouter(cfg, p, client).Run(":" + cfg.Port); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(1)
	}
}
