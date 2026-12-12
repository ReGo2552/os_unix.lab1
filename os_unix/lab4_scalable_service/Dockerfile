FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/manager ./cmd/manager \
 && CGO_ENABLED=0 go build -o /out/worker ./cmd/worker

FROM alpine:3.20 AS manager
COPY --from=builder /out/manager /manager
EXPOSE 8080
ENTRYPOINT ["/manager"]

FROM alpine:3.20 AS worker
COPY --from=builder /out/worker /worker
ENTRYPOINT ["/worker"]
