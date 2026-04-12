FROM golang:1.23-alpine AS builder

RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -o todo-planner main.go

FROM alpine:latest

RUN apk add --no-cache tzdata libc6-compat
ENV TZ=Europe/Moscow

WORKDIR /root/

COPY --from=builder /app/todo-planner .
COPY web ./web

EXPOSE 7540

ENV TODO_PORT=7540
ENV TODO_DBFILE=scheduler.db
ENV TODO_PASSWORD=12345

CMD ["./todo-planner"]