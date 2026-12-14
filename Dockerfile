FROM golang:1.27.5 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/lessweb .

FROM debian:bookworm-slim

RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates \
	&& rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=build /src/public ./public
COPY --from=build /src/design ./design
COPY --from=build /src/static ./static
COPY --from=build /out/lessweb /app/lessweb
COPY scripts/railway-start.sh /app/start
RUN chmod +x /app/start \
	&& test -f /app/public/static/css/base.css \
	&& test -f /app/public/static/js/htmx.min.js \
	&& test -f /app/public/static/fonts/geist-latin.woff2

ENV SERVER_HOST=0.0.0.0 \
	PB_DATA=/data

EXPOSE 8000
CMD ["/app/start"]
