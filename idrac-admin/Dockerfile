# ---------- Build stage ----------
FROM golang:1.25-alpine AS builder

WORKDIR /app

ENV GO111MODULE=on \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOPROXY=https://goproxy.cn,direct

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN go build -ldflags="-s -w" -o /app/bin/idrac-admin     ./cmd/server && \
    go build -ldflags="-s -w" -o /app/bin/idrac-worker    ./cmd/worker && \
    go build -ldflags="-s -w" -o /app/bin/idrac-scheduler ./cmd/scheduler

# ---------- Runtime stage ----------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime

WORKDIR /app

COPY --from=builder /app/bin/idrac-admin     /app/idrac-admin
COPY --from=builder /app/bin/idrac-worker    /app/idrac-worker
COPY --from=builder /app/bin/idrac-scheduler /app/idrac-scheduler
COPY configs /app/configs

EXPOSE 8080

ENTRYPOINT ["/app/idrac-admin"]
CMD ["-c", "/app/configs/config.yaml"]
