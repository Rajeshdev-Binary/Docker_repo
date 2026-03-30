FROM golang:1.22

WORKDIR /app
COPY . .

# Initialize module inside container
RUN go mod init calculator && go mod tidy
RUN go build -o myapp .

CMD ["./myapp"]
