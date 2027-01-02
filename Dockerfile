FROM node:26-bookworm-slim@sha256:91800df00693b328158b9ed5ed77eb28d63afdba500fed37789eed57dc17e214 AS frontend
WORKDIR /src
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN npm install --global pnpm@12.30.1 && pnpm install --frozen-lockfile
COPY web/index.html web/components.json web/tsconfig*.json web/vite.config.ts ./
COPY web/public public
COPY web/src src
RUN pnpm exec vp test && pnpm run build

FROM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS build
WORKDIR /src
RUN CGO_ENABLED=0 go install -tags="no_clickhouse no_mssql no_mysql no_sqlite3 no_ydb no_libsql no_vertica" github.com/pressly/goose/v3/cmd/goose@v3.30.2
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/cmd cmd
COPY api/internal internal
RUN go test ./... && CGO_ENABLED=0 go build -tags timetzdata -trimpath -o /surveyos ./cmd/server

FROM debian:bookworm-slim@sha256:8fc23199a66929a35c183c2592c022cd5a99f07fd512fc0e1b9cee4b7329fe2c
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates clamdscan curl \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /etc/clamav \
    && printf 'TCPAddr scanner\nTCPSocket 3310\n' > /etc/clamav/clamd.conf
WORKDIR /app
COPY --from=frontend /src/dist public
COPY --from=build /surveyos /usr/local/bin/surveyos
COPY --from=build /go/bin/goose /usr/local/bin/goose
COPY api/migrations migrations
USER 65532:65532
ENTRYPOINT ["surveyos"]
