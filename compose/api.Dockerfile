FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY common common
COPY service service
COPY deploy/sql deploy/sql
ARG API
RUN CGO_ENABLED=0 go build -trimpath -o /api ./service/$API/api && \
    sed -e 's/127.0.0.1:15432/postgres:5432/g' -e 's/127.0.0.1:16379/redis:6379/g' \
        -e 's/127.0.0.1:14222/nats:4222/g' -e 's/127.0.0.1:12379/etcd:2379/g' \
        service/$API/api/etc/$API.yaml > /api.yaml
FROM debian:13
WORKDIR /app
COPY --from=build /api /api.yaml ./
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
ENTRYPOINT ["/app/api","-f","/app/api.yaml"]
