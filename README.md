# Project Sentinel

A lightweight service resiliency platform built using **Go**, **React**, **WebSockets**, and **Docker**.

---

# Overview

Project Sentinel demonstrates how a gateway service can automatically route traffic between backend services and recover from failures using the Circuit Breaker pattern.

The system consists of:

* Primary API
* Secondary API
* Sentinel Gateway
* React Dashboard

When the Primary API becomes unavailable, Sentinel automatically routes traffic to the Secondary API and updates the dashboard in real time.

---

# Features

## Failover Routing

Sentinel forwards requests to the Primary API.

If the Primary API becomes unavailable, traffic is automatically redirected to the Secondary API.

---

## Circuit Breaker

The circuit breaker follows three states:

### CLOSED

Normal operation.

All requests are routed to the Primary API.

### OPEN

After three consecutive failures, Sentinel stops sending traffic to the Primary API and routes all requests directly to the Secondary API.

### HALF_OPEN

After a 10-second recovery period, Sentinel sends a test request to the Primary API.

* Success → Circuit returns to CLOSED
* Failure → Circuit returns to OPEN

---

## Metrics Endpoint

Sentinel exposes runtime metrics through:

```bash
GET /metrics
```

Example response:

```json
{
  "requests": 15,
  "failures": 3,
  "state": "OPEN",
  "route": "SECONDARY"
}
```

---

## Real-Time Telemetry

The dashboard receives live updates using WebSockets.

Endpoint:

```text
ws://localhost:8080/ws
```

Metrics are pushed from Sentinel to the frontend without requiring manual refreshes.

---

## React Dashboard

The dashboard displays:

* Circuit State
* Total Requests
* Failure Count
* Current Route

Circuit states are color coded:

* Green → CLOSED
* Yellow → HALF_OPEN
* Red → OPEN

---

## Network Fault Testing

Toxiproxy was used to simulate network latency and verify circuit breaker behavior under degraded network conditions.

---

# Architecture

```text
                 +----------------+
                 |    Frontend    |
                 +--------+-------+
                          |
                          |
                    WebSocket
                          |
                          v
                 +----------------+
                 |    Sentinel     |
                 +--------+-------+
                          |
              +-----------+-----------+
              |                       |
              v                       v

      +---------------+      +---------------+
      |  Primary API  |      | Secondary API |
      +---------------+      +---------------+
```

---

# Tech Stack

## Backend

* Go
* Gorilla WebSocket

## Frontend

* React
* Vite

## Infrastructure

* Docker
* Docker Compose

## Design Patterns

* Circuit Breaker
* Failover Routing
* WebSocket Telemetry

---

# Project Structure

```text
project-sentinel
│
├── primary-api
│   ├── Dockerfile
│   ├── go.mod
│   └── main.go
│
├── secondary-api
│   ├── Dockerfile
│   ├── go.mod
│   └── main.go
│
├── sentinel
│   ├── Dockerfile
│   ├── go.mod
│   ├── main.go
│   └── websocket.go
│
├── frontend
│   ├── Dockerfile
│   ├── package.json
│   └── src
│
├── docker-compose.yml
└── README.md
```

---

# Running Locally

## Terminal 1

```bash
cd primary-api
go run .
```

## Terminal 2

```bash
cd secondary-api
go run .
```

## Terminal 3

```bash
cd sentinel
go run .
```

## Terminal 4

```bash
cd frontend
npm install
npm run dev
```

Frontend URL:

```text
http://localhost:5173
```

---

# Running With Docker

From the project root:

```bash
docker compose up --build
```

Frontend URL:

```text
http://localhost:5173
```

---

# Testing Failover

Start all services.

Send requests through Sentinel:

```bash
curl localhost:8080/api
```

Stop the Primary API and continue sending requests.

Observe:

* Failure count increases
* Route changes to SECONDARY
* Circuit transitions to OPEN

Restart the Primary API.

After the recovery period:

* Circuit transitions to HALF_OPEN
* Successful test request closes the circuit
* Traffic resumes through the Primary API

---

# API Endpoints

## Sentinel

```text
GET /api
GET /metrics
WS  /ws
```

## Primary API

```text
GET /api
```

## Secondary API

```text
GET /api
```

# Author

Ved Kulkarni
