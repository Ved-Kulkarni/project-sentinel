package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Metrics struct {
	Requests int    `json:"requests"`
	Failures int    `json:"failures"`
	State    string `json:"state"`
	Route    string `json:"route"`
}

var requests = 0
var failures = 0

var state = "CLOSED"
var currentRoute = "PRIMARY"

var openTime time.Time

func metricsHandler(rw http.ResponseWriter, r *http.Request) {

	rw.Header().Set("Access-Control-Allow-Origin", "*")

	rw.Header().Set("Content-Type", "application/json")

	metrics := Metrics{
		Requests: requests,
		Failures: failures,
		State:    state,
		Route:    currentRoute,
	}

	json.NewEncoder(rw).Encode(metrics)
}

func apiHandler(rw http.ResponseWriter, r *http.Request) {

	rw.Header().Set("Access-Control-Allow-Origin", "*")

	requests++

	client := http.Client{Timeout: 200 * time.Millisecond}

	if state == "OPEN" {

		if time.Since(openTime) > 10*time.Second {

			state = "HALF_OPEN"

			fmt.Println("Circuit moved to HALF_OPEN")

		} else {

			currentRoute = "SECONDARY"

			response, err := client.Get("http://secondary-api:8082/api")

			if err != nil {

				http.Error(
					rw,
					"Secondary unavailable",
					http.StatusInternalServerError,
				)

				return
			}

			defer response.Body.Close()

			body, _ := io.ReadAll(response.Body)

			rw.Write(body)

			return
		}
	}

	response, err := client.Get("http://primary-api:8081/api")

	if err == nil {

		currentRoute = "PRIMARY"

		if state == "HALF_OPEN" {

			state = "CLOSED"
			failures = 0

			fmt.Println("Circuit CLOSED")
		}

		defer response.Body.Close()

		body, _ := io.ReadAll(response.Body)

		rw.Write(body)

		return
	}

	failures++

	if failures >= 3 {

		state = "OPEN"

		openTime = time.Now()

		fmt.Println("Circuit OPEN")
	}

	currentRoute = "SECONDARY"

	response, err = client.Get("http://secondary-api:8082/api")

	if err != nil {
		http.Error(
			rw,
			"Both services unavailable",
			http.StatusInternalServerError,
		)

		return
	}

	defer response.Body.Close()

	body, _ := io.ReadAll(response.Body)

	rw.Write(body)
}

func main() {

	http.HandleFunc("/api", apiHandler)

	http.HandleFunc("/metrics", metricsHandler)

	http.HandleFunc("/ws", websocketHandler)

	fmt.Println("Sentinel running on port 8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {fmt.Println(err)}
}