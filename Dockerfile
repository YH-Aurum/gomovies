FROM golang:1.27-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/gomovies .

FROM alpine:3.22
RUN adduser -D app
WORKDIR /app
COPY --from=builder /out/gomovies .
COPY config.yaml configProduction.yaml ./
RUN chown -R app /app
USER app
EXPOSE 8080
ENTRYPOINT ["./gomovies"]
