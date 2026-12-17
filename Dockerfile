FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27-alpine AS builder
WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY internal/ ./internal/

# 在构建机上交叉编译，避免通过模拟器运行 Go 编译器。
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -mod=readonly -trimpath -ldflags="-w -s" -o /out/bot .

FROM docker.io/library/alpine:3.24
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata && mkdir -p /app/config /app/data

COPY --from=builder /out/bot /app/bot
COPY version /app/config/version
COPY --chmod=755 entrypoint.sh /app/entrypoint.sh

ENV TZ=Asia/Shanghai
ENTRYPOINT ["/app/entrypoint.sh"]
CMD ["/app/bot"]
