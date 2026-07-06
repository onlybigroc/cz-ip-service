FROM golang:1.25.11-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o main main.go

FROM alpine:3.20

RUN apk add --no-cache libc6-compat

WORKDIR /app
COPY --from=builder /build/main /app/main
COPY --from=builder /build/static /app/static
COPY --from=builder /build/templates /app/templates

RUN chmod +x /app/main

ENTRYPOINT ["./main"]

EXPOSE 80
