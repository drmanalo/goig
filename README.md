# goig

Go client for the IG REST API and the services built on it:

- `tradingview/`: the **webhook bridge** deployed to k3s, with two routes on IG demo:
  - `POST /tradingview` opens or closes one position, or lists them.
  - `POST /straddle` receives `straddle.pine` alerts and places the morning straddle.
- `cmd/kafka/`: executes market orders from the `trade-signals` Kafka topic. `k8s/kafka-executor.yaml` deploys it, against a Kafka broker already running in the cluster (`kafka:9092`).

## Straddle bridge

```
TradingView alert ── HTTPS ──▶ Traefik ingress (k3s) ──▶ tradingview (pod) ──▶ IG REST API
```

At 06:00 GMT TradingView sends an `open` alert with today's entry/SL/TP and an `expire` time. The bridge places two IG **working STOP orders**: a buy above the range and a sell below it, each with its stop and limit attached, `GOOD_TILL_DATE` the `expire` time. IG removes whatever hasn't filled by then, so the bridge doesn't need to cancel anything. Closing a filled position is up to you. Other alert actions get a `200 ignored`.

`POST /straddle` must carry the webhook secret and, when `ALLOWED_IPS` is set, come from one of TradingView's addresses. `GET /health` returns `{"dry_run": …}`.

**Size and prices.** Every order is `SIZE` per point. `EPICS` maps each TradingView ticker to an IG epic and a multiplier from the chart's price to IG's level: `GBPUSD=CS.D.GBPUSD.MINI.IP:10000` turns 1.30225 into 13022.5. Leave the multiplier off (`:1`) for an epic IG quotes like the chart. A wrong multiplier makes IG reject the orders, so check the logged levels against IG during the dry run.

**No memory.** The bridge keeps no state. If TradingView sends the same `open` twice, it places a second pair of orders.

The logic lives in `internal/straddle`, the IG calls in `internal/ig`.

## Positions

`POST /tradingview` opens or closes one position at market, or lists the open ones. It has the same checks as `/straddle`: the webhook secret, `ALLOWED_IPS` when set, and `DRY_RUN`, which logs the order and answers `{"dry_run": true, "would": …}` instead of sending it. Unlike `/straddle` it answers only once IG has: `200` with IG's deal confirmation when accepted, `422` with it when IG rejects the deal, `502` when the call to IG fails, `400` for a bad request.

```sh
# open at market; stopDistance and limitDistance are in points and optional; currency defaults to GBP
curl -X POST https://<your host>/tradingview -d '{"secret":"…","action":"open",
  "epic":"CS.D.GBPUSD.MINI.IP","direction":"BUY","size":1,"stopDistance":20,"limitDistance":40}'

# close: direction is the opposite of the position's (SELL closes a BUY); size can be part of it
curl -X POST https://<your host>/tradingview -d '{"secret":"…","action":"close",
  "dealId":"DIAAAA…","direction":"SELL","size":1}'

curl -X POST https://<your host>/tradingview -d '{"secret":"…","action":"positions"}'
```

The `dealId` to close is in the `positions` reply, or in the confirmation of the open.

### Deploy

1. Put the keys from `k8s/secret.yaml.example` into `.env`. The following are needed:
   ```sh
   WEBHOOK_SECRET (`openssl rand -hex 24`)
   IG_USERNAME
   IG_PASSWORD
   IG_API_KEY
   IG_ACC_NUMBER (optional)
   ```

2. Build the image with `make build`, and `make build-kafka` for the executor.

3. Load it into k3s. The pods use `imagePullPolicy: Never`, so k3s runs only what you import.
   - On the k3s on this machine: `make k8s-build` (builds and imports, with `sudo`).
   - On k3s on another machine, such as a homelab node:
     ```sh
     docker save goig/tradingview:latest | ssh <k3s node> 'sudo k3s ctr images import -'
     ```

4. With kubectl on that cluster's context (`kubectl config use-context <name>`):
   ```sh
   make k8s-secret     # namespace trading and goig-secrets from .env; run again after changing .env
   make k8s-deploy     # configmap, deployment, service and ingress
   make k8s-logs
   ```
   `make k8s-status` lists what's running.

After a code change, import the image again and run `make k8s-restart`. On your local machine, `make k8s-redeploy` does all of it.

### TradingView alert

1. Open GBPUSD on the **1 hour** chart, with the settings you backtested. Use a feed close to IG's prices.
2. Paste the secret into **Automation → Webhook secret**.
3. Create an alert: Condition **Morning Straddle**, **alert() function calls only**, Notifications → **Webhook URL** `https://<your host>/straddle`.

Changing the script or its settings means deleting the alert and creating it again, because an alert keeps the version it was created with. On Essential and Plus plans, alerts expire after about two months.

### Notes

- **Good-till time** is sent as `goodTillDate` `yyyy/MM/dd HH:mm:ss` UTC. In the first live test, check that IG shows the expiry at the cutoff time.
- **Rejected orders.** If price is already past a level when the order arrives, IG rejects that side. The reason is logged and the other side still stands.

## Tests

`make test`. `internal/ig`'s `TestAuthenticate` logs in to IG demo with `.env`, so it fails without one; skip it with `go test ./... -skip TestAuthenticate`.
