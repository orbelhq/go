# The API in a small image: docker compose up, or orbel up.
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /api /app/api
COPY --chown=nonroot:nonroot storage /app/storage
COPY database /app/database
ENV APP_ENV=production PORT=8000
EXPOSE 8000
ENTRYPOINT ["/app/api"]
