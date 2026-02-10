FROM golang:1.25

WORKDIR /app

COPY . .

RUN go build -o app main.go

EXPOSE 3000

CMD ["./app"]