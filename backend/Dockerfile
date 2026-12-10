FROM --platform=$BUILDPLATFORM golang:1.27.1-alpine3.24 AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/fms-server ./cmd/fms-server

FROM alpine:3.24.4
WORKDIR /app
COPY --from=build /out/fms-server /app/fms-server
COPY config/config.prod.yaml /app/config/config.prod.yaml
ENV APP_ENV=prod
USER 65532:65532
EXPOSE 8091
ENTRYPOINT ["/app/fms-server"]
