# Orders API

RESTful API for order management, built with Go and Gin. The application allows clients to create and retrieve orders, persisting data in a NoSQL database and publishing domain events to Apache Kafka.

This project is focused on exploring backend development with Go, REST API design, NoSQL persistence, and event-driven architecture.

## Features

- **Create Order:** Receive and validate order information, persist it in a NoSQL database, and publish an `OrderCreated` event to Apache Kafka.
- **Get Order:** Retrieve an existing order by its unique identifier.
- **Event-Driven Architecture:** Publish domain events to Kafka, allowing other services to consume order lifecycle events.

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| POST | `/orders` | Create a new order |
| GET | `/orders/{id}` | Retrieve an order by ID |

### Order Creation Flow

1. Client sends an HTTP POST request to `/orders`.
2. Gin receives and validates the request.
3. The application processes the order creation.
4. The order is persisted in the database.
5. An `OrderCreated` event is published to an Apache Kafka topic.
6. The API returns the created order.

### Order Retrieval Flow

1. Client sends an HTTP GET request to `/orders/{id}`.
2. Gin receives the request and extracts the order ID.
3. The application queries the database.
4. The API returns the requested order.

## Getting Started

### Prerequisites

Make sure you have the following tools installed:

- [Go](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/)

### 1. Start the Infrastructure

The project uses Docker Compose to run its infrastructure dependencies, including MongoDB and Apache Kafka.

From the project root directory, run:

```bash
docker compose -f docker/docker-compose.yml up -d
```

To check whether the containers are running:

```bash
docker compose -f docker/docker-compose.yml ps
```

### 2. Run the API

Navigate to the `app` directory:

```bash
cd app
```

Run the application:

```bash
go run ./cmd/api
```

The API will start listening on the configured HTTP port.

### 3. Stop the Infrastructure

When you're done, stop the Docker containers:

```bash
docker compose -f docker/docker-compose.yml down
```

To remove the containers and their associated volumes:

```bash
docker compose -f docker/docker-compose.yml down -v
```

**Note:** Make sure the application configuration matches the connection settings exposed by the Docker Compose services.

## Tech Stack

- **Language:** Go
- **HTTP Framework:** Gin
- **Database:** MongoDB
- **Messaging:** Apache Kafka