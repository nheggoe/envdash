ARG GO_VERSION=1.27
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-trixie AS build

WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.23
ENV LOG_FORMAT=json

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /app \
    && chown -R app:app /app

WORKDIR /app
COPY --from=build --chown=app:app /out/server /usr/local/bin/server

USER app:app
ENTRYPOINT ["/usr/local/bin/server"]
