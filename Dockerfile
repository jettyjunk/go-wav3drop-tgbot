FROM golang:1.25 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/bot ./cmd/bot

FROM python:3.13-slim AS runtime
WORKDIR /app
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    ffmpeg \
    ca-certificates && \
    rm -rf /var/lib/apt/lists/*

RUN pip install --no-cache-dir "yt-dlp[default]"
COPY --from=denoland/deno:bin /deno /usr/local/bin/deno
COPY --from=builder /app/bot /app/bot

RUN useradd --create-home --uid 10001 botuser
USER botuser

ENTRYPOINT ["/app/bot"]