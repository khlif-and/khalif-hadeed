FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Pastikan wire_gen.go untuk khalif-hadeed SUDAH ADA sebelum build ini
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/api

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Jakarta

WORKDIR /root/
COPY --from=builder /app/server .
RUN mkdir -p uploads

EXPOSE 8084

CMD ["./server"]