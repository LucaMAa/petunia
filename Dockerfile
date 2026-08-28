FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /petunia .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /petunia /app/petunia
COPY cron_config.json /app/
COPY translations /app/translations
COPY assets /app/assets
EXPOSE 8080
CMD ["/app/petunia"]