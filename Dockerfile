FROM golang:1.24

# Установить путь для копирования
WORKDIR /app

# Установить модули го
COPY go.mod go.sum ./
RUN go.mod download

# Скопировать весь код
COPY . .

# Сборка
RUN CGO_ENABLED=0 GOOS=linux go build -o /docker-gs-ping

EXPOSE 8080

CMD ["/docker-gs-ping"]