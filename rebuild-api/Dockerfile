FROM golang:1.27.2-alpine AS build
WORKDIR /app
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=$GOPROXY
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api-server ./cmd/api-server

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata curl && adduser -D app
COPY --from=build /api-server /usr/local/bin/api-server
USER app
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=3s --start-period=15s CMD curl -fsS http://127.0.0.1:8080/api/v1/health || exit 1
ENTRYPOINT ["api-server"]
