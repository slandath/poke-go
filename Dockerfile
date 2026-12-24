# CI probe (spec 06): this comment only triggers docker-build; the PR is never merged.
# Build the Go binary with the checked-in views, guides, and vendored assets.
FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app .

# Minimal runtime image.
FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app

COPY --from=build /out/app ./app
COPY --from=build /src/public ./public

RUN mkdir -p storage/framework/cache storage/framework/sessions storage/framework/views storage/logs \
    && chown -R app:app storage public

USER app

EXPOSE 8000

ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

CMD ["sh", "-c", "./app migrate --force && exec ./app serve --host 0.0.0.0 --port ${PORT:-8000}"]
