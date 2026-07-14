# System Architecture

## Architecture Summary
TradieConnect MVP uses a monorepo with:
- one Next.js frontend application (`frontend`)
- one Golang backend application (`backend`)
- PostgreSQL as primary data store
- Redis reserved for clearly justified future use
- Docker Compose for local orchestration

The backend is a modular monolith to balance development speed and maintainability.

## Monorepo Structure
```text
/
├── .github/        # CI/CD workflows and repository automation
├── backend/        # Golang REST backend (modular monolith)
├── frontend/       # Next.js frontend
├── docs/           # Product, architecture, engineering, decisions
├── scripts/        # Development helpers
└── tmp/            # Local temporary workspace artifacts
```

## Responsibility Split
### Frontend (`frontend`)
- Render public and authenticated user interfaces.
- Manage client-side form UX and interaction states.
- Call backend REST APIs.
- Enforce route-level access UX (redirects, guards) using auth state.

### Backend (`backend`)
- Expose REST endpoints under `/api/v1`.
- Enforce authentication, authorization, validation, and business rules.
- Execute matching rules and manage job/quote/review lifecycle.
- Centralize runtime optional-capability toggles through admin-managed feature flags.
- Run deterministic quote analysis for customer comparison UX when `smart_quote_comparison` is enabled.
- Run deterministic lead-fit scoring for tradie routing when `smart_lead_matching` is enabled.
- Run deterministic availability aggregation by location/category when `tradie_availability_heatmap` is enabled.
- Run property-aware maintenance schedule generation when `ai_maintenance_planner` is enabled.
- Persist data in PostgreSQL.
- Emit operational logs and audit-sensitive events.

## AI Maintenance Planner Architecture
- Planner strategy combines deterministic maintenance rules with transparent property-aware adjustments.
- Core flow:
  1. customer stores property profile
  2. check feature flag `ai_maintenance_planner`
  3. evaluate baseline rules by property type
  4. apply property-aware modifiers (for example older home cadence, coastal checks)
  5. generate/update maintenance tasks with due dates
  6. expose timeline-ready tasks to frontend
- Planner entities:
  - `property_profiles`
  - `maintenance_tasks`
- Primary endpoints:
  - `POST /api/v1/properties`
  - `GET /api/v1/properties/{id}`
  - `POST /api/v1/properties/{id}/generate-maintenance-plan`
  - `GET /api/v1/properties/{id}/maintenance-tasks`
  - `POST /api/v1/maintenance/{task_id}/complete`
- Feature flag integration:
  - enabled: planner generation and task APIs are active
  - disabled: planner recommendation generation is blocked and UI remains hidden

## Smart Lead Matching Architecture
- Lead matching strategy uses a deterministic scoring layer on top of baseline category+service-area filtering.
- Core flow:
  1. fetch eligible candidate tradies
  2. compute weighted lead-fit score
  3. generate human-readable reasons and score breakdown
  4. persist ranked results into `job_matches`
  5. expose ranked leads to tradie and admin views
- Persisted fields include:
  - `lead_score`
  - `lead_reason`
  - `score_breakdown`
  - `routed_at`
- Primary endpoints:
  - `GET /api/v1/jobs/{job_id}/lead-matches`
  - `GET /api/v1/tradie/leads`
  - `GET /api/v1/tradie/leads/{id}`
  - `GET /api/v1/admin/jobs/{job_id}/lead-matches`
- Feature flag integration:
  - enabled: advanced lead-fit scoring and breakdown are produced
  - disabled: fallback to baseline deterministic matching behavior and compatibility fields

## Tradie Availability Heatmap Architecture
- Availability strategy uses deterministic aggregation over existing marketplace data (no predictive black-box model in MVP).
- Core flow:
  1. check feature flag `tradie_availability_heatmap`
  2. collect supply/activity signals from tradie profiles, service areas, jobs, and quotes
  3. aggregate by category + suburb/postcode (and grouped suburb/postcode views)
  4. compute `availability_score` (0-100)
  5. map score into `high`/`medium`/`low` levels
  6. return frontend-ready payloads for cards/indicators
- Availability service outputs:
  - `availability_score`
  - `availability_level`
  - `active_tradies`
  - `recent_jobs`
  - `recent_quotes`
  - `lead_acceptance_rate`
  - `job_completion_rate`
  - optional `avg_response_minutes` hint
- Primary endpoints:
  - `GET /api/v1/availability/categories`
  - `GET /api/v1/availability/suburbs`
  - `GET /api/v1/availability`
- Feature flag integration:
  - enabled: return calculated availability data
  - disabled: return disabled/empty payload so discovery/posting flows continue without heatmap surfaces

## Smart Quote Comparison Architecture
- Quote analysis service computes deterministic scores for quotes on a single job.
- Analysis factors: price, tradie rating, response speed, distance/proximity, completion-rate hint.
- Comparison endpoint: `GET /api/v1/jobs/{job_id}/quote-comparison`.
- Response includes per-quote score, insight badges, and `recommended_quote_id`.
- Feature flag integration:
  - enabled: return analyzed comparison payload
  - disabled: fallback payload reflects standard quote list behavior

## Job Photo AI Diagnosis Architecture
- Image diagnosis endpoint receives multipart uploads:
  - `POST /api/v1/jobs/image-diagnosis`
- Upload flow:
  1. validate image type/size/security
  2. store image via storage abstraction (`local` now, provider-swappable later)
  3. check feature flag `job_photo_ai_diagnosis`
  4. if enabled, run AI vision analysis and map issues to tradie categories
  5. return advisory suggestions to frontend
- Response contains `possible_issues`, `recommended_trades`, and `confidence`.
- Feature flag integration:
  - enabled: return AI-assisted diagnosis suggestions
  - disabled: skip AI analysis and return manual-flow fallback payload

## Data and Infrastructure
### PostgreSQL
- Source of truth for marketplace entities (users, jobs, quotes, reviews, etc.).
- Managed via migrations.

### Redis (Deferred)
- Not required for initial MVP.
- Can be introduced later for caching, rate-limiting support, or queue-like workflows if bottlenecks appear.

### Local Development Stack
- Docker Compose runs frontend, backend, and postgres for local development.
- Local `.env` configuration drives app settings.

## Deployment Concept (MVP)
- Frontend and backend deployed as separate services.
- Database managed as dedicated PostgreSQL instance.
- Reverse proxy or platform routing sends API traffic to backend and web traffic to frontend.
- Initial deployments prioritize reliability and observability over advanced scaling patterns.

## Architectural Principles
- Keep module boundaries explicit.
- Keep core logic in backend services, not controllers.
- Keep contract clarity between frontend and backend.
- Avoid premature distributed system complexity.
