# URL Health Checker API

A simple concurrent REST API built in Go that checks the availability and response time of multiple URLs.

## Features

- Concurrent URL checking using Goroutines
- REST API using net/http
- JSON request/response
- Error handling
- Response time measurement

## Run the Project

go run main.go

## Endpoint

POST /check

Example request:

{
  "urls": [
    "https://google.com",
    "https://github.com",
    "https://fakeurltest123.com"
  ]
}

