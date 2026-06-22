# Project Sentinel

A lightweight service resiliency platform built using Go, React, WebSockets, Docker, and Toxiproxy.

---

# Overview

Project Sentinel demonstrates how a gateway service can automatically route traffic between backend services and recover from failures using the Circuit Breaker pattern.

The system consists of:

* Primary API
* Secondary API
* Sentinel Gateway
* React Dashboard
* Toxiproxy (for chaos testing)

When the Primary API becomes unavailable or experiences network degradation, Sentinel automatically redirects traffic to the Secondary API and updates the dashboard in real time.

---

# Features

## Failover Routing

Sentinel forwards requests to the Primary API during normal operation.

If the Primary API fails or becomes unhealthy, traffic is automatically redirected to the Secondary API.

---

## Circuit Breaker

The Circuit Breaker follows three states:

### CLOSED

Normal operation.

All requests are routed to the Primary API.

### OPEN

After three consecutive failures, Sentinel stops sending traffic to the Primary API and routes requests directly to the Secondary API.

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

Example:

```json
{
  "requests": 15,
  "failures": 3,
  "state": "OPEN",
  "route": "SECONDARY"
}
```

---

## WebSocket Telemetry

The dashboard receives real-time updates through WebSockets.

Endpoint:

```text
ws://localhost:8080/ws
```

Metrics are pushed from Sentinel to connected clients without requiring manual refreshes.

---

## React Dashboard

The dashboard displays:

* Circuit State
* Request Count
* Failure Count
* Active Route

Circuit states are color coded:

* Green → CLOSED
* Yellow → HALF_OPEN
* Red → OPEN

---

# Architecture

```text
                 +----------------+
                 |    Frontend    |
                 +--------+-------+
                          |
                     WebSocket
                          |
                          v
                 +----------------+
                 |    Sentinel    |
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

# Architectural Decisions

## Circuit Breaker

The Circuit Breaker pattern was implemented to improve resilience.

Instead of continuously sending requests to a failing service, Sentinel tracks failures and opens the circuit after a threshold is reached.

This prevents repeated requests to unhealthy services and allows traffic to be routed to a healthy backup service.

---

## React Dashboard

React was chosen to provide a lightweight monitoring dashboard that displays the current state of the system.

The dashboard provides visibility into:

* Circuit state
* Failure count
* Request count
* Current routing destination

---

## WebSockets

WebSockets were used instead of frequent polling.

This allows Sentinel to push updates immediately whenever metrics change, reducing unnecessary network requests and improving responsiveness.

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

Frontend:

```text
http://localhost:5173
```

---

# Running With Docker

From the project root:

```bash
docker compose up --build
```

Frontend:

```text
http://localhost:5173
```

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

---

# Failover Testing

Start all services:

```bash
docker compose up --build
```

Stop the Primary API:

```bash
docker stop project-sentinel-primary-api-1
```

Send requests:

```bash
curl localhost:8080/api
```

Observe:

* Failure count increases
* Route changes to SECONDARY
* Circuit transitions to OPEN

Restart Primary:

```bash
docker start project-sentinel-primary-api-1
```

After the recovery period, the circuit transitions through HALF_OPEN and returns to CLOSED.

---

# Toxiproxy Chaos Testing

Toxiproxy was used to simulate network degradation and validate Circuit Breaker behavior.

## Create Proxy

```bash
curl -X POST http://localhost:8474/proxies \
-H "Content-Type: application/json" \
-d '{
  "name":"primary",
  "listen":"0.0.0.0:8666",
  "upstream":"primary-api:8081"
}'
```

## Inject Latency

```bash
curl -X POST http://localhost:8474/proxies/primary/toxics \
-H "Content-Type: application/json" \
-d '{
  "name":"latency_down",
  "type":"latency",
  "stream":"downstream",
  "attributes":{
    "latency":5000
  }
}'
```

## Expected Behaviour

* Sentinel timeout is 200ms
* Toxiproxy injects 5000ms latency
* Requests to Primary begin timing out
* Failure count increases
* Circuit transitions to OPEN
* Traffic is redirected to Secondary

This validates that the system can tolerate degraded network conditions without requiring a complete service outage.

---

# Technologies Used

## Backend

* Go
* Gorilla WebSocket

## Frontend

* React
* Vite

## Infrastructure

* Docker
* Docker Compose
* Toxiproxy

## Design Patterns

* Circuit Breaker
* Failover Routing
* Real-Time Telemetry

---

# Future Improvements

* Persistent metrics storage
* Prometheus integration
* Kubernetes deployment
* Automated Toxiproxy scenarios
* Health-check endpoints

---

# Author

Ved Kulkarni