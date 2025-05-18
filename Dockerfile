FROM golang:1.24 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o server ./tradingview
FROM debian:bookworm-slim

WORKDIR /app
RUN apt-get update && apt-get install -y ca-certificates && update-ca-certificates
COPY --from=builder /app/server .

ENV DOCKER_HOST_ADDRESS=localhost
ENV TRADINGVIEW_PORT=8080
# Labels for Glance
LABEL glance.description="TradingView Webhook" \
      glance.icon="di:go" \
      glance.name="TradingView" \
      glance.url="http://${DOCKER_HOST_ADDRESS:?err}:${TRADINGVIEW_PORT:?err}"

EXPOSE 8080
CMD ["./server"]
