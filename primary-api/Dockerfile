FROM golang:1.25

WORKDIR /app

COPY . .

RUN go build -o primary-api .

EXPOSE 8081

CMD ["./primary-api"]