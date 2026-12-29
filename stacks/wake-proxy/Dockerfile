FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod .
RUN go mod download
COPY main.go .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/wake-proxy .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates
COPY --from=build /out/wake-proxy /usr/local/bin/wake-proxy
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/wake-proxy"]
