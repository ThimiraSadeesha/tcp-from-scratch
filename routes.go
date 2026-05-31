package main

import "net/http"

func registerEndpoints(endpoints *Endpoints) {
	endpoints.add("/route-1", GET, func(request *http.Request) (StatusCode, string) {
		return OK, "Hello, You hit Route One!"
	})

	endpoints.add("/route-1", POST, func(request *http.Request) (StatusCode, string) {
		buf := make([]byte, 1024)
		request.Body.Read(buf)
		return OK, "Hello, Route One got: " + string(buf)
	})

	endpoints.add("/route-2", GET, func(request *http.Request) (StatusCode, string) {
		return OK, "Hello, You hit Route Two!"
	})
}
