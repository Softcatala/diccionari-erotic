# --- Build stage ---
FROM golang:1.27-alpine@sha256:eb61c3873c97416fff0116553fff65d67a3549f72e11d9758849a689cdd8b523 AS builder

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
