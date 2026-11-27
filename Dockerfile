FROM golang:1.26.11-bookworm

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

RUN go build -o server ./cmd/server

CMD ["./server"]