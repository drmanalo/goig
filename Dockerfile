FROM golang:1.25 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./tradingview

# distroless/static has CA certificates and no shell; the pod runs it as uid 10001.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /server /server
ENV TRADINGVIEW_PORT=8080
EXPOSE 8080
ENTRYPOINT ["/server"]
