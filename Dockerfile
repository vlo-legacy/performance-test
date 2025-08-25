FROM golang:1.24 AS builder
WORKDIR /app
COPY go.mod ./
COPY go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api .
# The run stage
FROM alpine:3
WORKDIR /app
ARG SERVICE_VERSION
ENV SERVICE_VERSION=$SERVICE_VERSION
COPY --from=builder /app/api .
EXPOSE 8123
CMD ["./api"]