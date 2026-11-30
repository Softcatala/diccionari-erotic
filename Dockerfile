# --- Build stage ---
FROM golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ cmd/
COPY css/ css/
COPY data/ data/
COPY internal/ internal/
COPY js/ js/
COPY public/ public/

RUN go run ./cmd/build-assets

ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o diccionari-erotic ./cmd/server

# --- Final image ---
FROM scratch

WORKDIR /app

COPY --from=builder /app/diccionari-erotic .

EXPOSE 80

CMD ["./diccionari-erotic"]
