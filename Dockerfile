FROM golang:1.23-alpine AS build

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN go build -o multithreading .

FROM alpine:3.20

WORKDIR /app

COPY --from=build /app/multithreading .

ENTRYPOINT ["./multithreading"]
