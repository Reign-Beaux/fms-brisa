FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /fms-server ./cmd/fms-server
FROM debian:bookworm-slim
WORKDIR /app
COPY --from=build /fms-server ./fms-server
COPY config/ ./config/
CMD ["./fms-server"]
