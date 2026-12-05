# ADR 0001: Use Go as the Programming Language

- **Status:** Accepted
- **Date:** 2026-12-05

## Context

The project requires a programming language suitable for building RESTful APIs and backend services.

Go was selected primarily as a learning opportunity, aiming to develop practical experience with its language features, concurrency model, standard library, ecosystem, and backend development practices.

Additionally, Go is widely adopted for cloud-native applications, microservices, distributed systems, and infrastructure tooling.

## Decision

Use **Go (Golang)** as the primary programming language for the Orders API.

The project will explore Go's core capabilities, including:

- Concurrency using goroutines and channels.
- Error handling and interfaces.
- Dependency management with Go Modules.
- HTTP server development.
- Clean and maintainable code organization.
- Integration with external services and infrastructure.

## Consequences

### Positive

- Develop practical experience with Go.
- Understand Go's approach to concurrency and parallelism.
- Explore a language widely used in backend and cloud-native development.
- Build a foundation for developing scalable microservices.

### Negative

- Initial learning curve due to Go's language conventions and programming paradigms.
- Some implementation patterns may require adapting concepts learned from other programming languages.