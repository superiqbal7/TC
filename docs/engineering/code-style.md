# Code Style

## Purpose
Define coding standards for consistent, maintainable implementation across frontend and backend.

## General Standards
- Prefer readability over cleverness.
- Keep functions focused and short where practical.
- Name variables, functions, and files to reflect business intent.
- Add concise comments for non-obvious logic and generated files.

## Frontend Standards (Next.js + TypeScript)
### TypeScript
- Use strict typing; avoid `any` unless justified.
- Define clear DTO/types for API contracts.
- Co-locate domain types near usage or shared typed API layer.

### Component Structure
- Keep presentational and domain logic reasonably separated.
- Reuse `components/ui` primitives before introducing new patterns.
- Prefer explicit props over hidden shared mutable state.

### Form Handling
- Use schema-driven validation aligned with backend requirements.
- Surface field-level errors clearly.
- Keep submit flow resilient to slow/failing network calls.

### State Management
- Prefer local/component state first.
- Use shared state only for cross-page/session concerns.
- Avoid over-engineered global state for MVP.

## Backend Standards (Golang)
### Idiomatic Go
- Follow standard Go formatting and naming.
- Keep packages cohesive and domain-aligned.
- Return explicit errors and handle them immediately.

### Layering Rules
- Handlers remain thin: parse, auth context, delegate, respond.
- Services hold business logic and workflow orchestration.
- Repositories isolate database access concerns.
- Avoid leaking persistence details into handlers.

### Error Handling
- Use typed/domain errors in service layer.
- Map errors consistently to HTTP status codes.
- Include request identifiers in logs and API error envelopes.

### Logging
- Use structured logs.
- Log meaningful domain events and failures with context keys.
- Do not log sensitive secrets or raw credentials.

## Documentation and Comments
- Every feature change updates relevant docs.
- Public module interfaces should be self-explanatory and documented when non-obvious.
- Comments should explain why, not restate obvious code behavior.

## Testing Expectations
- Add tests for critical business logic.
- Keep tests readable and deterministic.
- Prefer table-driven tests in Go where appropriate.
