package main

import (
	"net/http"
	"encoding/json"
	"time"
)

type Response struct{
	Service string `json:"service"`
	Message string `json:"message"`
	TimeStamp string `json:"timestamp"`
}

func apiHandler(rw http.ResponseWriter, r *http.Request){
	response := Response{
		Service: "Secondary",
		Message: "Response from Secondary API",
		TimeStamp: time.Now().String(),
	}

	rw.Header().Set("Content-Type", "application/json")

	json.NewEncoder(rw).Encode(response)
}

func main(){
	http.HandleFunc("/api", apiHandler)
	println("Server is running on port 8082")
	http.ListenAndServe(":8082", nil)
}