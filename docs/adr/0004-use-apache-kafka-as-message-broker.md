# ADR 0004: Use Apache Kafka as the Event Broker

- **Status:** Accepted
- **Date:** 2026-12-05

## Context

The Orders API needs to publish domain events when relevant business operations occur.

For example, when an order is successfully created, the application should publish an `OrderCreated` event, allowing other services to consume and react to that event independently.

An event-driven architecture was selected to explore asynchronous communication, event publishing and consumption, and integration patterns commonly used in distributed systems.

Apache Kafka was selected because it is one of the most widely adopted open-source event streaming platforms, with extensive industry adoption, documentation, and community support.

## Decision

Use **Apache Kafka** as the event streaming platform for the Orders API.

The application will publish domain events to Kafka topics whenever relevant business operations occur.

Initially, the following event will be supported:

- `OrderCreated`: Published after a new order is successfully created and persisted.

Kafka integration will be implemented through an infrastructure adapter, keeping messaging concerns independent of the application's business logic.

## Consequences

### Positive

- Gain practical experience with Apache Kafka.
- Explore event-driven architecture and asynchronous communication.
- Understand topics, partitions, producers, consumers, and consumer groups.
- Enable future integration with independent services.
- Learn concepts widely used in distributed systems and microservices architectures.

### Negative

- Introduces additional infrastructure and operational complexity.
- Requires managing Kafka availability and connectivity.
- Event delivery and processing introduce eventual consistency considerations.
- Requires handling message delivery guarantees, retries, and potential duplicate processing.

## Alternatives Considered

- **RabbitMQ:** A widely adopted message broker supporting traditional messaging patterns and asynchronous communication.
- **Amazon SQS:** A fully managed AWS messaging service that reduces infrastructure management responsibilities.

Kafka was preferred because of its widespread adoption in event streaming architectures and its relevance to the project's learning objectives.