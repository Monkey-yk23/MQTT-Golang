# IoT Backend (Go + MQTT + Worker Pool)

This project is a lightweight IoT backend built in Go. It consumes MQTT messages, processes them concurrently using a worker pool, and stores readings in an in-memory store.

---

## Architecture Overview

The system follows a simple event-driven pipeline:


### Components

- **MQTT Broker (EMQX)**: receives and distributes messages
- **Subscriber**: connects to MQTT, subscribes to topics, forwards messages
- **Handler**: parses and validates incoming payloads
- **Worker Pool**: processes messages concurrently
- **Service Layer**: business logic (validation, timestamp handling)
- **Store**: in-memory persistence layer

---

## Running the Project

### 1. Start everything

Run the full stack using Docker Compose:

```bash
docker compose up --build
```
This will start all the service including EMQX Dashboard / EMQX Web Client exposed at 127.0.0.1:80
Visit the address 
register ws address as localhost
ws port 9001
