FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o vale-dos-ecos ./cmd/vale-dos-ecos \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o importar-postgres ./cmd/importar-postgres

FROM alpine:3.21
RUN apk add --no-cache wget ca-certificates && adduser -D -u 1000 vale
WORKDIR /app
ENV HOST=0.0.0.0 PORT=3737 BANCO=/app/dados/vale.db
COPY --from=build /app/vale-dos-ecos /app/importar-postgres ./
COPY LICENSE NOTICE ./
RUN mkdir -p dados && chown vale:vale dados
USER vale
VOLUME /app/dados
EXPOSE 3737
HEALTHCHECK CMD wget -qO- http://127.0.0.1:3737/api/estado || exit 1
CMD ["./vale-dos-ecos"]
