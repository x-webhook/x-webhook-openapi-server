FROM golang:1.22-alpine as build


WORKDIR /app

COPY . /app

RUN go env -w GOPROXY=https://goproxy.cn,direct
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ./webhook-openapi-server cmd/cli/main.go




FROM alpine:latest

USER root

COPY --from=build /app/webhook-openapi-server /app/webhook-openapi-server
RUN chmod +x /app/webhook-openapi-server

EXPOSE 50051

WORKDIR /app

CMD ["./webhook-openapi-server"]
