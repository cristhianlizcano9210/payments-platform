FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
COPY vendor/ vendor/
COPY . .
RUN go build -mod=vendor -o payments-api .

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/payments-api .
EXPOSE 8080
CMD ["./payments-api"]
