FROM golang:1.25.1-alpine3.21
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o main .

EXPOSE 8080
CMD ["./main"]