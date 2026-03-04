
FROM golang:1.25-alpine AS builder
WORKDIR /app


COPY go.mod go.sum ./
RUN go mod download


COPY . .


RUN go build -o main ./cmd/server/main.go


FROM alpine:latest
WORKDIR /root/

RUN apk add --no-cache tzdata

ENV TZ=UTC


COPY --from=builder /app/main .
COPY --from=builder /app/.env . 

EXPOSE 8080
CMD ["./main"]