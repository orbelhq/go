# The API in a small image: docker compose up, or orbel up.
FROM golang:1.26.12@sha256:32e4116251cf38ec753a68834050bf4c973d3fd6678ffc02a0d932d1bcd4b0f3 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bin/ ./cmd/api ./cmd/orbel

# Images pinned by digest; Dependabot moves the pins forward.
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
WORKDIR /app
COPY --from=build /bin/api /bin/orbel /app/
COPY --chown=nonroot:nonroot storage /app/storage
COPY database /app/database
# Listen on every interface of the container: the port is published on 127.0.0.1 of the host only.
ENV APP_ENV=production HOST=0.0.0.0 PORT=8000
EXPOSE 8000
# The orbel binary probes GET /ready, so a shell-less image needs no curl: unhealthy until the database answers.
HEALTHCHECK --interval=10s --timeout=5s --start-period=30s --retries=3 CMD ["/app/orbel", "ready"]
ENTRYPOINT ["/app/api"]
