FROM golang:1.27.1-bookworm AS builder

WORKDIR /src
COPY ./backend/go.mod ./backend/go.sum ./
RUN go mod download

COPY ./backend ./
RUN CGO_ENABLED=0 go build -o /out/api_server ./cmd/api_server

FROM debian:bookworm-slim
RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates tzdata \
	&& rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /out/api_server ./api_server
COPY ./deploy/build/api_server/entrypoint.sh ./entrypoint.sh
RUN chmod a+rx ./entrypoint.sh

ENTRYPOINT ["sh", "./entrypoint.sh"]
