FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY config config
COPY internal internal
COPY pkg pkg
RUN CGO_ENABLED=0 go build -o /app ./cmd/app

FROM gcr.io/distroless/static
COPY --from=build /app /app
COPY migrations /migrations
ENV HTTP_PORT=8080 DB_PATH=/data/marketplace.db MIGRATIONS_DIR=/migrations
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/app"]
