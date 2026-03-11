FROM golang:1.25.4-trixie AS buildmaster

ARG MAXMIND_ACCT
ARG MAXMIND_KEY

ENV PATH="/usr/local/go/bin:${PATH}"

WORKDIR /app

COPY src /app

RUN go mod init main || true

RUN  go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main .

WORKDIR /tmp

RUN curl -L -u "$MAXMIND_ACCT:$MAXMIND_KEY" "https://download.maxmind.com/geoip/databases/GeoLite2-Country/download?suffix=tar.gz" | tar zxvf - --strip-components=1

FROM debian:trixie-slim 

WORKDIR /app

COPY --from=buildmaster /app/main /app/main
COPY --from=buildmaster /tmp/GeoLite2-Country.mmdb /app

CMD ["/app/main"]

