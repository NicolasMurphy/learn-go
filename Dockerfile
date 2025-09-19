FROM golang:1.25-alpine
WORKDIR /app
COPY go.mod main.go ./
COPY audio/ ./audio/
RUN go mod tidy && go build -o audio-mangler .
CMD ["./audio-mangler"]
