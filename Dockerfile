ARG GO_VERSION=1.27.4
FROM golang:${GO_VERSION}-alpine AS build

WORKDIR /src
RUN apk add --no-cache build-base
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.22
RUN apk add --no-cache ca-certificates libgcc \
    && addgroup -S app \
    && adduser -S -G app app
COPY --from=build --chown=app:app /out/api /app/api
USER app:app
EXPOSE 8080
ENTRYPOINT ["/app/api"]
