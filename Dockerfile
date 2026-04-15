FROM golang:1.26

WORKDIR /usr/src/app

COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Build from correct main package
RUN go build -o app ./cmd/server

CMD ["./app"]