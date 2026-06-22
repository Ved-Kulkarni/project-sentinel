FROM golang:1.25

WORKDIR /app

COPY . .

RUN go build -o secondary-api .

EXPOSE 8082

CMD ["./secondary-api"]