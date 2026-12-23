# ---- build ----
FROM golang:1.26-alpine AS build
WORKDIR /src

# Cache deps
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/server .

# ---- run ----
FROM alpine:3.22
RUN apk add --no-cache ca-certificates && \
    adduser -D -u 10001 appuser
COPY --from=build /out/server /usr/local/bin/server
EXPOSE 11080
USER appuser
ENTRYPOINT ["/usr/local/bin/server"]
