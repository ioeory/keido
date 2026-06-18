FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /keido-api ./cmd/server

FROM alpine:3.21
RUN adduser -D -h /app keido
WORKDIR /app
COPY --from=build /keido-api .
USER keido
EXPOSE 8080
CMD ["./keido-api"]
