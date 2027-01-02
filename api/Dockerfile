FROM golang:1.27.5-bookworm AS build
WORKDIR /src
RUN CGO_ENABLED=0 go install -tags="no_clickhouse no_mssql no_mysql no_sqlite3 no_ydb no_libsql no_vertica" github.com/pressly/goose/v3/cmd/goose@v3.30.2
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN go test ./... && CGO_ENABLED=0 go build -trimpath -o /surveyos ./cmd/server

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates clamdscan curl \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /etc/clamav \
    && printf 'TCPAddr scanner\nTCPSocket 3310\n' > /etc/clamav/clamd.conf
WORKDIR /app
COPY --from=build /surveyos /usr/local/bin/surveyos
COPY --from=build /go/bin/goose /usr/local/bin/goose
COPY migrations migrations
USER 65532:65532
ENTRYPOINT ["surveyos"]
