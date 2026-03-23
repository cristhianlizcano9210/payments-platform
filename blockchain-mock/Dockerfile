FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go mod init blockchain-mock && go build -o blockchain-mock .

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/blockchain-mock .
EXPOSE 8081
CMD ["./blockchain-mock"]
