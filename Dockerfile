FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/xhashsphere ./cmd/xhashsphere

FROM alpine:3.22

RUN adduser -D -H -s /sbin/nologin appuser

WORKDIR /app
COPY --from=builder /out/xhashsphere /app/xhashsphere

USER appuser

EXPOSE 8081

ENTRYPOINT ["/app/xhashsphere"]
