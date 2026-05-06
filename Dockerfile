FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /scheduler .

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /scheduler /app/scheduler
COPY web /app/web

RUN mkdir -p /data

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db
ENV TODO_PASSWORD=

EXPOSE 7540

CMD ["/app/scheduler"]
