# ---- base: shared module cache ----
FROM golang:1.25 AS base
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

# ---- dev: hot reload, used by docker-compose locally ----
FROM base AS dev
RUN go install github.com/air-verse/air@latest
CMD ["air"]

# ---- build: compile a single static binary ----
FROM base AS build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server

# ---- prod: tiny final image Coolify ships ----
FROM gcr.io/distroless/static-debian12 AS prod
COPY --from=build /server /server
EXPOSE 8080
# Coolify should health-check GET /health over HTTP. The binary also supports:
#   /server healthcheck   (exit 0/1) for a Docker HEALTHCHECK if you prefer.
ENTRYPOINT ["/server"]
