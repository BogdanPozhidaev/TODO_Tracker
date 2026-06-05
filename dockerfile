FROM golang:1.25.6 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o todo-server ./main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/todo-server .

COPY --from=builder /app/web ./web

ENV TODO_PORT=7540
ENV TODO_DBFILE=scheduler.db

EXPOSE 7540

CMD ["./todo-server"]