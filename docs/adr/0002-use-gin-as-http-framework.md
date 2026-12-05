# ADR 0002: Use Gin as the HTTP Framework

- **Status:** Accepted
- **Date:** 2026-12-05

## Context

The project requires an HTTP framework to expose RESTful endpoints, handle incoming requests, validate payloads, and manage HTTP responses.

Go provides a built-in HTTP package (`net/http`), which is sufficient for implementing REST APIs. However, using a third-party framework provides an opportunity to explore the Go web development ecosystem.

Gin was selected because it is one of the most widely adopted web frameworks in the Go ecosystem.

According to the JetBrains Go Ecosystem 2025 survey, Gin was used by approximately 48% of surveyed Go developers, making it the leading third-party web framework in the survey.

## Decision

Use **Gin** as the HTTP framework for the Orders API.

Gin will be responsible for:

- HTTP routing and endpoint registration.
- Request parameter extraction.
- JSON request binding and validation.
- HTTP middleware integration.
- HTTP response handling.
- Managing HTTP status codes.

The framework will be isolated within the infrastructure layer to avoid coupling the application's business logic to Gin-specific implementations.

## Consequences

### Positive

- Learn a widely adopted framework in the Go ecosystem.
- Simplify HTTP routing and request handling.
- Explore middleware and request validation.
- Keep HTTP-related concerns separate from business logic through the Hexagonal Architecture.

### Negative

- Introduces an external dependency that could be avoided by using the standard library.
- Requires understanding Gin-specific abstractions and conventions.
- Adds some framework coupling to the HTTP adapter implementation.

## Alternatives Considered

- **net/http:** Go's standard HTTP package. A lightweight alternative that avoids external framework dependencies.
- **Echo:** Another popular and lightweight Go web framework.
- **Fiber:** A web framework inspired by Express.js, with a different underlying HTTP implementation.