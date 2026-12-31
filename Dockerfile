FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o vale-dos-ecos ./cmd/vale-dos-ecos \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o importar-postgres ./cmd/importar-postgres

FROM alpine:3.21@sha256:bc21487101ae47172509130ee1092cc273a831968d64b617776d1f69c81e42ab
RUN apk add --no-cache ca-certificates && adduser -D -u 1000 vale
WORKDIR /app
ENV HOST=0.0.0.0 PORT=3737 BANCO=/app/dados/vale.db
COPY --from=build /app/vale-dos-ecos /app/importar-postgres ./
COPY LICENSE NOTICE ./
RUN mkdir -p dados && chown vale:vale dados
USER vale
VOLUME /app/dados
EXPOSE 3737
HEALTHCHECK CMD ["./vale-dos-ecos", "-healthcheck"]
CMD ["./vale-dos-ecos"]
