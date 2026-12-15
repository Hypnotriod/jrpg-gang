FROM golang:alpine AS builder
WORKDIR /app
COPY . .
RUN go build -ldflags "-s -w" -o main cmd/default/main.go

FROM alpine
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/configuration ./configuration

EXPOSE 8080
ENV PORT=8080
CMD [ "/app/main" ]
