# Backend Architecture

## Backend Style
TradieConnect backend is a Golang modular monolith exposing REST APIs.

Why this architecture for MVP:
- Fast iteration in one deployable service.
- Clear separation of business domains.
- Lower operational overhead than microservices.
- Strong path to future extraction if specific modules outgrow monolith boundaries.

## High-Level Module Set
- `auth`
- `users`
- `customers`
- `tradies`
- `businesses`
- `categories`
- `jobs`
- `matching`
- `quotes`
- `quoteanalysis`
- `imagediagnosis`
- `availability`
- `maintenance`
- `reviews`
- `admin`
- `featureflags`
- `notifications`
- `media`

## Layered Module Structure
Each module follows consistent layers:
- `handler`: HTTP transport, auth/context parsing, request/response mapping.
- `service`: business rules, orchestration, state transitions.
- `repository`: data access and persistence isolation.
- `model`: persistence/domain data structures.
- `dto`: request/response contracts.
- `validation`: payload and domain validation helpers.

## Module Interaction Rules
- Handlers call services only.
- Services call repositories and internal collaborators.
- Repositories do not call services.
- Cross-module calls use explicit service interfaces.
- Shared utilities remain minimal and generic.
- Runtime optional capability checks (for example AI planner availability) should call the `featureflags` service instead of hardcoding booleans in handlers.
- Quote analysis rules must remain deterministic (no opaque AI scoring in MVP).
- Lead routing rules must remain deterministic and transparent (no black-box tradie ranking in MVP).
- Photo diagnosis outputs are advisory only and must not auto-assign final job category.

## Maintenance Module
`maintenance` module responsibilities:
- `handler`: expose customer property + maintenance task endpoints.
- `service`: orchestrate property profile ownership checks, deterministic rule execution, schedule generation, and task completion lifecycle.
- `repository`: persist/read property profiles and maintenance tasks with ownership-safe lookups.
- `dto`: request/response contracts for property and maintenance timeline views.
- `model`: maintenance entities and generated rule-task payloads.

Planner behavior:
- baseline rules vary by property type (house/apartment/etc.).
- deterministic property-aware enhancements adjust recommendations by:
  - property age
  - location signals (for example coastal environments)
- generated tasks include interval + next due date and remain user-manageable.

Feature-flag behavior:
- `ai_maintenance_planner` ON: planner generation and task lifecycle endpoints are active.
- `ai_maintenance_planner` OFF: planner recommendation generation endpoints return disabled behavior while core marketplace workflows continue.

## Availability Module
`availability` module responsibilities:
- `handler`: expose public availability APIs for category/location and suburb heatmap views.
- `service`: orchestrate feature-flag gating, validation, deterministic score calculation, and level mapping.
- `repository`: aggregate tradie supply/activity signals from SQL queries.
- `dto`: availability response contracts for frontend visualization.
- `model`: internal aggregate rows and normalized signal payloads.

Deterministic scoring behavior:
- score components are based on transparent marketplace signals:
  - active tradie supply
  - recent quote activity
  - lead acceptance ratio
  - recent completion ratio
- score is normalized to 0-100 and mapped to:
  - `high` (`> 70`)
  - `medium` (`40-70`)
  - `low` (`< 40`)

Feature-flag behavior:
- `tradie_availability_heatmap` ON: availability data is returned.
- `tradie_availability_heatmap` OFF: APIs return disabled/empty payload without disrupting core marketplace flows.

## Lead Matching Strategy (Matching Module Extension)
Lead-fit routing is implemented as an extension of the existing `matching` module to avoid duplicate module boundaries in MVP.

Responsibilities:
- `handler`: expose tradie lead routes, customer lead-match routes, and admin inspection route.
- `service`: evaluate candidate tradies, calculate weighted fit score, generate explainable reasons, and orchestrate fallback behavior.
- `repository`: candidate lookup, score persistence, ranked lead retrieval, and score-breakdown reads.
- `dto`: response contracts including lead score and score breakdown.
- `model`: scoring inputs and persisted score metadata.

Scoring behavior:
- deterministic weighted scoring (category, location, rating, response speed, availability, verification)
- graceful defaults when optional metrics are missing
- persisted `score_breakdown` for debugging and governance visibility

Feature-flag behavior:
- `smart_lead_matching` ON: advanced lead-fit scoring is applied.
- `smart_lead_matching` OFF: baseline deterministic matching is used.
- If advanced scoring path fails, service falls back to baseline matching and must not block job creation.

## Quote Analysis Module
`quoteanalysis` module responsibilities:
- `handler`: expose customer quote comparison endpoint per job.
- `service`: compute deterministic weighted score and insight badges.
- `repository`: fetch quote/job/tradie/service-area data required for comparison inputs.
- `dto`: comparison response contract for frontend.
- `model`: internal scoring input/output structs.

Feature-flag behavior:
- `smart_quote_comparison` ON: service returns scored comparison output.
- `smart_quote_comparison` OFF: service returns fallback aligned to normal quote list behavior.

## Image Diagnosis Module
`imagediagnosis` module responsibilities:
- `handler`: parse multipart upload requests and expose diagnosis endpoint.
- `service`: validate files, store image, run feature-flag-gated AI diagnosis, map issues to trade/category recommendations.
- `repository`: load category metadata used for issue-to-category mapping.
- `dto`: diagnosis request/response contracts.
- `model`: diagnosis analysis/storage entities.

Associated platform responsibilities:
- `internal/platform/storage`: storage abstraction for local filesystem/S3-style backends.
- `internal/ai/vision_client.go`: AI vision provider abstraction for model-swappable analysis.

Feature-flag behavior:
- `job_photo_ai_diagnosis` ON: run vision analysis and return suggestions.
- `job_photo_ai_diagnosis` OFF: still store image but return fallback/manual guidance output.

## Request Lifecycle
1. Request enters handler.
2. Middleware handles request id, recovery, CORS, logging, and auth placeholders.
3. Handler validates request shape and delegates to service logic.
4. Repository performs database operations.
5. Handler returns standardized response envelope.

## Error and Logging Pattern
- Services return typed domain/application errors.
- Handlers map errors to consistent HTTP response format.
- Structured logs include request id, status code, method, and path.

## Transaction and Consistency Strategy
- Use database transactions for multi-step writes within a module.
- Prefer synchronous consistency for MVP critical flows.
- Avoid distributed transaction patterns in MVP.

## Testing Strategy by Layer
- Service layer: unit tests for business rules.
- Repository layer: integration tests against PostgreSQL where practical.
- Handler layer: endpoint behavior tests for core routes.

## Package Layout (Step 03 Foundation)
```text
backend/
├── cmd/
│   └── server/
├── internal/
│   ├── config/
│   ├── server/
│   ├── middleware/
│   ├── common/
│   │   └── response/
│   ├── platform/
│   │   ├── database/
│   │   └── logger/
│   └── modules/
├── migrations/
└── scripts/
    └── migrate/
```
