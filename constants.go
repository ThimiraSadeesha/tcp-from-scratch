package main

type HttpMethod string

const (
	GET    HttpMethod = "GET"
	POST   HttpMethod = "POST"
	PATCH  HttpMethod = "PATCH"
	PUT    HttpMethod = "PUT"
	DELETE HttpMethod = "DELETE"
)

type StatusCode string

const (
	OK               StatusCode = "200 OK"
	MethodNotAllowed StatusCode = "405 Method Not Allowed"
	NotFound         StatusCode = "404 Not Found"
)
