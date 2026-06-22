package main

import (
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
	"net/http"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func websocketHandler(
	rw http.ResponseWriter,
	r *http.Request,
) {

	conn, err := upgrader.Upgrade(
		rw,
		r,
		nil,
	)

	if err != nil {
		return
	}

	defer conn.Close()

	for {

		metrics := Metrics{
			Requests: requests,
			Failures: failures,
			State:    state,
			Route:    currentRoute,
		}

		data, _ := json.Marshal(
			metrics,
		)

		err := conn.WriteMessage(
			websocket.TextMessage,
			data,
		)

		if err != nil {
			return
		}

		time.Sleep(
			1 * time.Second,
		)
	}
}