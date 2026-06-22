package main

import (
	"encoding/json"
	"net/http"
	"time"
)

type Response struct {
	Service   string `json:"service"`
	Message   string `json:"message"`
	TimeStamp string `json:"timestamp"`
}

func apiHandler(rw http.ResponseWriter, r *http.Request) {
	response := Response{
		Service:   "Primary",
		Message:   "Response from Primary API",
		TimeStamp: time.Now().String(),
	}

	rw.Header().Set("Content-Type", "application/json")

	json.NewEncoder(rw).Encode(response)
}

func main() {
	http.HandleFunc("/api", apiHandler)
	println("Starting server on port 8081")
	http.ListenAndServe(":8081", nil)
}
