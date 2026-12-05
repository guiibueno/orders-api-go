# ADR 0003: Use MongoDB as the NoSQL Database

- **Status:** Accepted
- **Date:** 2026-12-05

## Context

The Orders API requires persistent storage for order information.

A NoSQL database was selected to explore document-oriented data modeling, data persistence, and database integration using Go.

Two alternatives were considered:

- **MongoDB:** A document-oriented NoSQL database.
- **Amazon DynamoDB:** A fully managed NoSQL database service provided by AWS.

Although DynamoDB is already part of the developer's daily professional experience, MongoDB was selected to expand technical knowledge and gain hands-on experience with a different NoSQL database technology.

MongoDB is also widely adopted in the developer ecosystem, providing a mature ecosystem of tools, documentation, and community resources.

## Decision

Use **MongoDB** as the primary database for the Orders API.

Order documents will be stored in MongoDB collections, using BSON documents to represent order information.

The database integration will be implemented through an infrastructure adapter, keeping persistence concerns isolated from the application's business logic.

## Consequences

### Positive

- Gain practical experience with MongoDB.
- Explore document-oriented data modeling and schema flexibility.
- Learn MongoDB's Go driver and database integration patterns.
- Expand knowledge beyond AWS DynamoDB.
- Keep the database implementation isolated through the Hexagonal Architecture.

### Negative

- Introduces another database technology to learn and maintain.
- Requires understanding MongoDB-specific concepts, including indexes, collections, and document operations.
- Adds operational responsibilities when running and managing a MongoDB instance.

## Alternatives Considered

- **Amazon DynamoDB:** A managed NoSQL database already familiar to the developer. It was not selected because the project aims to explore a different database technology.
- **PostgreSQL:** A relational database that could also support the application's persistence requirements, but would not fulfill the initial goal of exploring document-oriented NoSQL databases.