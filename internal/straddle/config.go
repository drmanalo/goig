package straddle

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Config holds settings from environment variables
type Config struct {
	AllowedIPs     []string // empty: anyone with the secret
	ClientIPHeader string   // header the ingress puts the caller's address in
	DryRun         bool
	Epics          map[string]Epic // TradingView ticker -> IG epic
	Port           string
	Secret         string
	Size           float64 // per point, for every order
}

// Epic is an IG epic and the multiplier from TradingView prices to its level units.
type Epic struct {
	Epic   string
	Factor float64
}

func (c Config) String() string {
	return fmt.Sprintf("{DryRun:%v Size:%g Epics:%v AllowedIPs:%v ClientIPHeader:%q Port:%s}",
		c.DryRun, c.Size, c.Epics, c.AllowedIPs, c.ClientIPHeader, c.Port)
}

// ParseEpics turns "GBPUSD=CS.D.GBPUSD.MINI.IP:10000" into {ticker: epic}.
func ParseEpics(s string) (map[string]Epic, error) {
	out := map[string]Epic{}
	for _, item := range strings.Split(s, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		bad := fmt.Errorf("EPICS entry '%s' must look like GBPUSD=CS.D.GBPUSD.MINI.IP:10000", item)
		ticker, rest, _ := strings.Cut(item, "=")
		epic, factor, hasFactor := strings.Cut(rest, ":")
		e := Epic{Epic: strings.TrimSpace(epic), Factor: 1}
		if ticker = strings.ToUpper(strings.TrimSpace(ticker)); ticker == "" || e.Epic == "" {
			return nil, bad
		}
		if hasFactor {
			f, err := strconv.ParseFloat(strings.TrimSpace(factor), 64)
			if err != nil || f <= 0 {
				return nil, bad
			}
			e.Factor = f
		}
		out[ticker] = e
	}
	if len(out) == 0 {
		return nil, errors.New("EPICS is empty")
	}
	return out, nil
}

// Load reads the settings through lookupEnv
func Load(lookupEnv func(string) (string, bool)) (Config, error) {
	get := func(key, def string) string {
		if v, _ := lookupEnv(key); v != "" {
			return v
		}
		return def
	}

	if strings.ToUpper(get("IG_ENV", "DEMO")) != "DEMO" {
		return Config{}, errors.New("IG_ENV must be DEMO: this bridge only trades the demo account")
	}
	for _, key := range []string{"WEBHOOK_SECRET", "IG_USERNAME", "IG_PASSWORD", "IG_API_KEY", "EPICS"} {
		if get(key, "") == "" {
			return Config{}, fmt.Errorf("%s is not set", key)
		}
	}
	secret := get("WEBHOOK_SECRET", "")
	if len(secret) < 16 {
		return Config{}, errors.New("WEBHOOK_SECRET must be at least 16 characters")
	}
	size, err := strconv.ParseFloat(strings.TrimSpace(get("SIZE", "1")), 64)
	if err != nil || size <= 0 {
		return Config{}, errors.New("SIZE must be a positive number")
	}
	epics, err := ParseEpics(get("EPICS", ""))
	if err != nil {
		return Config{}, err
	}
	var allowed []string
	for _, ip := range strings.Split(get("ALLOWED_IPS", ""), ",") {
		if ip = strings.TrimSpace(ip); ip != "" {
			allowed = append(allowed, ip)
		}
	}

	dry := strings.ToLower(strings.TrimSpace(get("DRY_RUN", "true")))
	return Config{
		AllowedIPs:     allowed,
		ClientIPHeader: get("CLIENT_IP_HEADER", ""),
		DryRun:         dry == "1" || dry == "true" || dry == "yes" || dry == "on",
		Epics:          epics,
		Port:           get("TRADINGVIEW_PORT", get("PORT", "8080")),
		Secret:         secret,
		Size:           size,
	}, nil
}
