FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o vercel-proxy .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/vercel-proxy /usr/local/bin/vercel-proxy
EXPOSE 3000
ENTRYPOINT ["vercel-proxy"]
CMD ["--addr", ":3000"]
