# syntax=docker/dockerfile:experimental
FROM golangci/golangci-lint:v2.15.0 AS base

WORKDIR /app
COPY go.* ./
RUN --mount=type=ssh go mod download
COPY . .
RUN --mount=type=ssh go mod tidy

FROM base AS lint
RUN golangci-lint run --timeout 10m0s ./...

FROM base AS test
RUN go test -v -coverprofile=cover.out ./...
RUN go tool cover -func=cover.out

FROM base AS build
RUN --mount=type=ssh CGO_ENABLED=0 GOOS=linux go build -o main .


FROM alpine:3.25 AS final
WORKDIR /app
RUN touch .env
COPY --from=build /app/main .
CMD ["/app/main"]
