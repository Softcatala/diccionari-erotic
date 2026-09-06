# --- Build stage ---
FROM golang:1.27-alpine@sha256:4c9fe60190a2a3350ddc51de80d0224b8a6698d12bdfc999fee45ea9d6c46dbc AS builder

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
