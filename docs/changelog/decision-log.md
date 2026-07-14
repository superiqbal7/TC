# Decision Log

## 2026-03-08

### DEC-001: MVP matching is rules-based first
- Status: Accepted
- Decision: Use deterministic rules-based matching for initial job-to-tradie routing.
- Rationale: Faster to implement, easier to audit, and aligned with MVP validation goals.
- Impact: No AI dependency in early architecture; matching logic must stay transparent.

### DEC-002: Launch with narrow market scope
- Status: Accepted
- Decision: Start with one city and limited categories (initially plumbing and electrical).
- Rationale: Reduces operational complexity and improves speed of marketplace validation.
- Impact: Product, operations, and metrics should optimize for depth in a small market first.

### DEC-003: Manual tradie validation in MVP
- Status: Accepted
- Decision: Provider verification is manual in early releases.
- Rationale: Establishes trust without premature automation.
- Impact: Admin workflows are required from early milestones.

### DEC-004: MVP priority is marketplace validation over feature breadth
- Status: Accepted
- Decision: Focus on core customer-to-tradie connection and completion loop.
- Rationale: Business risk is market fit, not advanced feature completeness.
- Impact: Defer advanced AI and heavy automation until core loop KPIs are proven.

### DEC-005: Monorepo structure is apps/web + apps/api with docs/infra/scripts support
- Status: Superseded
- Decision: Organize implementation as a monorepo with a single Next.js frontend app and single Golang backend app.
- Rationale: Keeps frontend/backend collaboration tight while preserving clear ownership boundaries.
- Impact: Replaced by DEC-011 to align repository layout with Step 01 execution.

### DEC-006: Backend architecture is modular monolith with fixed module boundaries
- Status: Accepted
- Decision: Use module-oriented Go backend with layered handler/service/repository/model/dto/validation pattern.
- Rationale: Balances MVP velocity with maintainability and controlled complexity.
- Impact: New backend work must be implemented inside module boundaries, not ad hoc packages.

### DEC-007: REST API convention standard uses /api/v1 and standardized envelope responses
- Status: Accepted
- Decision: Apply consistent route naming, status code usage, pagination, and success/error envelopes.
- Rationale: Reduces integration ambiguity between frontend and backend.
- Impact: Endpoint implementations and frontend API clients must follow documented conventions.

### DEC-008: Git workflow uses main/develop with short-lived feature branches
- Status: Accepted
- Decision: Adopt structured branching and conventional commit prefixes.
- Rationale: Improves collaboration clarity and release discipline from day one.
- Impact: PR and merge workflow must follow documented engineering standards.

### DEC-009: Agent master context is mandatory operating framework for repository AI work
- Status: Accepted
- Decision: Establish `docs/prompts/agent-master-context.md` as the single source of truth for AI agent behavior, implementation discipline, and documentation governance.
- Rationale: Prevents architectural drift, scope creep, and inconsistent agent output across steps.
- Impact: Every future coding step must follow this framework and keep docs/changelog synchronized.

### DEC-010: Step roadmap is mandatory execution sequence for MVP build
- Status: Accepted
- Decision: Establish `docs/prompts/step-prompts.md` as the canonical, sequential implementation roadmap for MVP delivery.
- Rationale: Keeps all coding agents aligned on phase order, step boundaries, and incremental delivery discipline.
- Impact: Future implementation requests should expand and execute these steps in order unless a logged decision updates roadmap sequencing.

### DEC-011: Repository implementation layout uses `frontend/` and `backend/`
- Status: Accepted
- Decision: Execute Step 01 with top-level `frontend` and `backend` directories instead of `apps/web` and `apps/api`.
- Rationale: Explicitly required by Step 01 implementation instructions and keeps setup aligned with current bootstrap constraints.
- Impact: Architecture, roadmap, and agent-context docs must reference `frontend` and `backend` as canonical paths.

### DEC-012: Frontend foundation standardizes route groups and shared UI/system layers
- Status: Accepted
- Decision: Implement Step 02 frontend architecture using App Router route groups (`(public)`, `(auth)`, `(customer)`, `(tradie)`, `(admin)`), shared layout/navigation primitives, React Hook Form + Zod form validation, TanStack Query provider wiring, and a centralized API client/auth foundation.
- Rationale: Establishes a consistent frontend skeleton that keeps pages thin, encourages component reuse, and prevents ad-hoc feature implementations.
- Impact: All future frontend feature work should build on these route groups and shared foundations rather than introducing parallel patterns.

## 2026-03-09

### DEC-013: Backend foundation standardizes on net/http + middleware chain + golang-migrate
- Status: Accepted
- Decision: Use Go `net/http` with explicit middleware chaining and versioned route registration for Step 03, and adopt `golang-migrate` for SQL migrations.
- Rationale: Keeps the backend foundation lightweight, idiomatic, and easy to evolve while providing a production-compatible migration workflow from day one.
- Impact: Future backend modules should register under `/api/v1` via the shared router pattern and ship schema changes as SQL migrations managed by `golang-migrate`.

### DEC-014: Database platform layer is split into focused primitives for Step 04
- Status: Accepted
- Decision: Split database foundation responsibilities into discrete packages/files for connection bootstrap, DSN/URL generation, health checks, and shared repository primitives (`Executor`, `InTx`).
- Rationale: Reduces coupling in the platform layer and gives future modules consistent, testable DB utilities without introducing ORM abstractions.
- Impact: Repository implementations in future steps should depend on these shared DB primitives and keep business data access logic inside module repositories.

### DEC-015: Authentication uses JWT access tokens with single-role assignment in MVP
- Status: Accepted
- Decision: Implement Step 05 authentication with bcrypt password hashing, HS256 JWT access tokens, and role assignment via `users`, `roles`, and `user_roles` (one role per user for MVP).
- Rationale: Provides a secure, simple auth baseline aligned with modular monolith architecture and current role-based routing needs without introducing session stores or complex auth providers.
- Impact: Protected endpoints should use auth middleware context (`RequireAuth`) and future RBAC enforcement should build on the role claim + persisted role mapping.

### DEC-016: Categories module uses generated slugs and auth-protected admin CRUD
- Status: Accepted
- Decision: Implement Step 06 categories with public read endpoints and admin CRUD endpoints guarded by authentication middleware, while generating canonical slugs from category names in the service layer.
- Rationale: Keeps category URLs stable and human-readable, ensures write operations are protected, and avoids premature RBAC hardening before dedicated authorization step.
- Impact: Future modules should reference categories by ID or slug, and admin-only enforcement can be tightened by enabling `RequireRole(\"admin\")` checks when RBAC enforcement is activated.

### DEC-017: Tradie onboarding profile IDs use UUID, linked user IDs remain BIGINT
- Status: Accepted
- Decision: Implement Step 07 tradie onboarding with UUID primary keys on `tradie_profiles`, while keeping `user_id` as BIGINT foreign key to existing `users.id` from Step 05 auth foundation.
- Rationale: Preserves compatibility with the already shipped authentication schema while still introducing UUID profile identifiers for public tradie resources.
- Impact: API consumers should treat tradie profile IDs as UUID strings, and future schema evolution to UUID user IDs would require a coordinated auth migration.

### DEC-018: Customer profile IDs use UUID, linked user IDs remain BIGINT
- Status: Accepted
- Decision: Implement Step 08 customer profiles with UUID primary keys on `customer_profiles`, while keeping `user_id` as BIGINT to remain compatible with `users.id`.
- Rationale: Maintains consistency with the current auth schema and mirrors the Step 07 tradie profile identity approach.
- Impact: Customer profile APIs expose UUID profile identifiers, and any future migration of `users.id` to UUID would require coordinated schema changes across auth and profile modules.

### DEC-019: Jobs are owned by customer profile UUID and editable only while open
- Status: Accepted
- Decision: Implement Step 09 jobs with `jobs.customer_id` referencing `customer_profiles.id` (UUID), and enforce update/edit operations only when job status is `open`.
- Rationale: Keeps ownership tied to marketplace customer profiles (not raw auth users), and prevents ambiguous updates once a job is cancelled or completed.
- Impact: Job endpoints first resolve authenticated user -> customer profile, and return `409` for edit attempts on non-open jobs.

### DEC-020: Matching v1 runs synchronously after job creation with deterministic scoring
- Status: Accepted
- Decision: Trigger matching service immediately after successful job creation, using deterministic rules (category + service area checks with transparent score/reason output).
- Rationale: Provides immediate marketplace feedback in MVP without async infrastructure and keeps matching behavior auditable.
- Impact: New jobs attempt to generate `job_matches` in the same request flow, and customer/tradie match endpoints read from persisted match records.

### DEC-021: Quote lifecycle uses one active quote per tradie/job and customer-led decisioning
- Status: Accepted
- Decision: Step 11 quote implementation enforces a unique quote per `(job_id, tradie_id)`, allows tradies to submit quotes only for their own eligible matches on open jobs, and allows job-owning customers to accept/reject submitted quotes.
- Rationale: Keeps MVP quote behavior deterministic and easy to reason about while preventing duplicate quote spam for the same lead.
- Impact: Accepting a quote marks competing submitted quotes as rejected and updates competing match statuses to rejected; job status itself is not auto-transitioned in Step 11 and remains managed by later lifecycle steps.

### DEC-022: Review trust metrics are dynamically aggregated from published reviews
- Status: Accepted
- Decision: Step 12 review implementation computes tradie `rating` and `review_count` dynamically from `app.reviews` where status is `published`, instead of maintaining denormalized counters during write/moderation operations.
- Rationale: Keeps MVP review logic simpler, avoids stale summary drift across review moderation state changes, and preserves deterministic transparency.
- Impact: Tradie listing/detail queries include review aggregation joins; admin hide/publish actions immediately affect public trust metrics without additional synchronization jobs.

### DEC-023: Admin governance state is stored on tradie profiles with centralized audit logging
- Status: Accepted
- Decision: Step 13 stores tradie governance flags directly on `tradie_profiles` (`verification_status`, `is_featured`) and logs governance actions to `admin_actions` with `admin_user_id` as `BIGINT` to match existing `users.id`.
- Rationale: Keeping verification/featured state on the primary tradie entity reduces query complexity for MVP moderation and avoids extra joins or synchronization; `BIGINT` admin IDs preserve schema consistency with the current auth foundation.
- Impact: Admin moderation endpoints can update governance state and return latest profile status in one operation, while audit rows provide a basic action trail for verification, featuring, category CRUD, and review moderation.

### DEC-024: Local demo flow is standardized via seeded accounts and sample marketplace data
- Status: Accepted
- Decision: Provide a deterministic local demo bootstrap using `make demo-ready` (migrations + seed) with predefined admin/customer/tradie credentials and linked sample entities (profiles, jobs, matches, quotes, reviews).
- Rationale: Reduces onboarding friction, makes UI workflows immediately testable, and avoids repeated manual setup for every development session.
- Impact: Future feature steps should preserve seed compatibility and keep local smoke-testing flows runnable from Make targets.

### DEC-025: Tradie discovery search remains PostgreSQL-backed with URL-driven filters
- Status: Accepted
- Decision: Implement Step 14 discovery as a single filtered `GET /api/v1/tradies` endpoint using composable SQL predicates (category, location, rating, verification, featured, free-text search) and deterministic sort/pagination rules, while keeping frontend filter state in the URL query string.
- Rationale: Delivers meaningful discovery improvements without external search infrastructure, keeps logic transparent for MVP, and makes filtered views shareable/reload-safe.
- Impact: Future ranking/search enhancements should extend the same endpoint contract first; no Elasticsearch/OpenSearch dependency is introduced at MVP stage.

### DEC-026: UI feedback patterns are standardized with reusable loading/empty/error components
- Status: Accepted
- Decision: Step 15 introduces shared feedback primitives (`LoadingSkeleton`, `PageLoadingIndicator`, `EmptyStateCard`, `ErrorMessage`) and applies them across public, customer, tradie, and admin views instead of ad-hoc inline messages.
- Rationale: Consistent UX patterns reduce user confusion, improve perceived quality, and keep frontend pages maintainable without duplicating state-specific UI logic.
- Impact: Future UI work should reuse these shared components for fetch states and action feedback before adding new page-specific variants.

### DEC-027: Security hardening uses middleware-first controls with sanitized service inputs
- Status: Accepted
- Decision: Step 16 applies security and abuse protections through shared middleware (security headers + configurable in-memory rate limiting), enforces route-level RBAC via `RequireRole`, and sanitizes user-provided text in service normalization paths before persistence.
- Rationale: Middleware-first controls keep protections consistent across modules, while service-layer sanitization reduces stored XSS risk without introducing heavy external dependencies at MVP stage.
- Impact: New endpoints should be assigned to appropriate rate-limit buckets, protected routes should use `RequireRole` where applicable, and new text fields should pass through the shared sanitizer before DB writes.

### DEC-028: Introduce pre-seed UX redesign with guest-first conversion flows
- Status: Accepted
- Decision: Insert a dedicated implementation step before seed data (new Step 17) to implement conversion-focused UX redesign, guest-first customer job posting, guest-first tradie/business onboarding, and anonymous preview/demo experiences.
- Rationale: Marketplace validation requires not only backend capability but also strong activation and onboarding conversion. A login-first or placeholder-like UX would undercut real-world validation quality.
- Impact: Product/requirements/frontend architecture docs now treat guest-first conversion as core MVP scope, and roadmap order is updated to `Step 17 UX redesign`, `Step 18 Seed Data`, `Step 19 MVP Readiness`.

### DEC-029: Guest wizards use late account creation on top of existing auth/profile APIs
- Status: Accepted
- Decision: Implement customer/tradie guest onboarding as frontend multi-step wizards that collect intent first and create/sign-in accounts near final submission, then persist profile/job data through existing module endpoints.
- Rationale: Delivers conversion-first behavior without introducing parallel temporary-account infrastructure in MVP, keeping backend complexity low and flows deterministic.
- Impact: `/start-job` and `/join-tradie` rely on register/login fallback behavior (register then login if account exists) and reuse existing customers/tradies/jobs APIs; preview dashboard routes remain read-only marketing experiences.

### DEC-030: Autocomplete UX uses provider-swappable local AU datasets in MVP
- Status: Accepted
- Decision: Implement location autocomplete through a provider abstraction (`LocationSearchProvider`) backed by a local AU suburb/postcode dataset for MVP, and pair it with job-type autocomplete driven by popular job presets + category hints.
- Rationale: Delivers immediate high-clarity UX and low-digital-literacy support without introducing external API dependencies before seed/demo stabilization.
- Impact: Hero + guest onboarding flows now rely on shared autocomplete components and can later switch to external geolocation providers without rewriting form UI logic.

### DEC-031: Public UX baseline enforces readability-first contrast over stylistic darkness
- Status: Accepted
- Decision: Apply a corrective redesign baseline where public surfaces prioritize dark text on light cards, stronger CTA/button contrast, brighter royal/cobalt accents, and larger typography hierarchy; dark mode remains supported but cannot reduce legibility.
- Rationale: Conversion and trust suffered from faint text and muddy contrast in the prior visual pass, especially for low-digital-literacy users.
- Impact: Shared tokens/components now enforce higher contrast by default, and future UI changes should preserve readability and scanability before decorative styling.

### DEC-032: Public theme defaults to light blue/white with Manrope as global UI font
- Status: Accepted
- Decision: Set the default first-load theme to light mode, establish `Manrope` as the primary UI font with `"Avenir Next", "Segoe UI", sans-serif` fallbacks, and move public card surfaces to token-driven `bg-card` styles instead of hardcoded white backgrounds.
- Rationale: Users reported low readability and white-text-on-white-surface bugs; a light-first blue/white baseline plus consistent typography improves immediate legibility and product clarity.
- Impact: Theme initialization, shared design tokens, and public surface components now assume a blue/white default while preserving optional dark mode toggle behavior.

### DEC-033: Dashboard UI adopts analytics-style patterns with native lightweight components
- Status: Accepted
- Decision: Introduce reusable dashboard primitives (`DashboardStatCard`, `Sparkline`), multi-tone status indicators, and market-style comparison tables while avoiding external charting/UI frameworks.
- Rationale: The product needed clearer information hierarchy and premium readability similar to modern data platforms, but with marketplace-focused UX and minimal dependency overhead.
- Impact: Customer/tradie/admin dashboards and quote/lead views now share consistent analytics visual patterns, and future KPI surfaces should reuse these primitives instead of bespoke card/table implementations.

### DEC-034: AI Job Planner is advisory-first with deterministic fallback
- Status: Accepted
- Decision: Introduce `POST /api/v1/ai/job-planner` and integrate it into the guest job wizard as an advisory pre-fill step; planner suggestions map to existing category IDs when possible, but final category remains user-editable. If external AI fails or is disabled, a deterministic local fallback planner is used.
- Rationale: Improves first-time customer clarity without creating hard runtime dependency on external AI or removing user control from core marketplace submission flows.
- Impact: Job onboarding now supports natural-language planning assistance, environment config includes optional AI provider settings, and frontend wizard UX shows planner suggestions while preserving manual override behavior.

### DEC-035: Demo environment seeds a deterministic multi-scenario marketplace dataset
- Status: Accepted
- Decision: Expand Step 18 seeding to a deterministic, idempotent scenario catalog covering mixed tradie governance states, multiple customer profiles, and representative jobs/matches/quotes/reviews across major categories and locations.
- Rationale: A minimal seed set was insufficient for validating discovery filters, dashboard summaries, moderation workflows, and quote/review lifecycle behavior during demos.
- Impact: `make demo-ready` and `make demo-reset` now produce a richer local environment where public, customer, tradie, and admin flows can be tested without manual data setup.

### DEC-036: Step 19 readiness is enforced through a repeatable command gate
- Status: Accepted
- Decision: Standardize MVP readiness verification through `make readiness`, which prepares demo data and runs backend tests, frontend quality checks, and API smoke validation across role-critical flows.
- Rationale: Manual spot checks were inconsistent and risked launch drift between documentation and implementation.
- Impact: MVP readiness can be rerun deterministically before demos/releases, and review output is documented in `docs/engineering/mvp-readiness-review.md`.

### DEC-037: Optional capabilities are governed by centralized admin feature flags
- Status: Accepted
- Decision: Introduce a dedicated `featureflags` module and admin control surface (`/admin/feature-flags`) to toggle advanced/optional capabilities (AI planner, guest flows, preview mode, theme switcher, advanced UX modules) without redeploying.
- Rationale: Marketplace core must stay stable while optional capabilities are rolled out safely and can be disabled quickly during demos or pilot operations.
- Impact: Frontend visibility and selected backend endpoints now resolve behavior through centralized feature-flag checks, and every flag update is audit logged in `app.admin_actions`.

### DEC-040: Introduce deterministic quote scoring to guide customer decisions
- Status: Accepted
- Decision: Add a quote analysis layer that evaluates quotes by weighted deterministic signals (price competitiveness, tradie rating, response speed, distance/proximity, and completion-rate hint) and returns explainable insight badges.
- Rationale: Customers struggle to compare quotes quickly; deterministic scoring improves clarity without opaque AI behavior.
- Impact: Customer quote comparison flow now consumes a dedicated comparison endpoint, and logic is gated by `smart_quote_comparison` feature flag with fallback to normal quote-list behavior when disabled.

### DEC-041: Introduce AI-assisted image diagnosis for job creation
- Status: Accepted
- Decision: Allow customers to upload job photos and analyze them through a provider-swappable AI vision layer to produce advisory `possible_issues` and `recommended_trades` suggestions.
- Rationale: Many users cannot describe technical problems accurately in text; visual diagnosis improves category selection and lead quality.
- Impact: Job creation flows now include image upload + diagnosis UX, analysis is gated by `job_photo_ai_diagnosis`, and final category selection remains user-editable.

### DEC-042: Introduce transparent lead-fit scoring for tradie routing
- Status: Accepted
- Decision: Enhance lead routing with deterministic tradie fit scoring using marketplace signals such as category fit, location fit, rating, responsiveness, and quote history, while storing score breakdown and human-readable reasons.
- Rationale: Improves lead quality for tradies and response outcomes for customers without introducing opaque ranking behavior.
- Impact: Routing now applies weighted lead-fit scoring when `smart_lead_matching` is enabled, and falls back to baseline deterministic matching when disabled or when advanced scoring fails.

## 2026-03-10

### DEC-043: Smart lead routing extends the existing matching module with lead-first route aliases
- Status: Accepted
- Decision: Implement Step 21 by extending `matching` module handler/service/repository layers instead of creating a parallel `leadmatching` runtime module, and expose lead-first route aliases (`/tradie/leads`, `/jobs/{id}/lead-matches`) while preserving legacy `/matches` endpoints for compatibility.
- Rationale: Keeps MVP architecture simpler, avoids duplicate persistence/service logic, and allows UI migration to lead-first terminology without breaking existing quote flows.
- Impact: Lead scoring, reasons, and breakdown data are now served through both legacy and lead-first routes, and admin diagnostics are available via `GET /api/v1/admin/jobs/{job_id}/lead-matches`.

### DEC-044: Availability signals are deterministic, aggregate-based, and feature-flag controlled
- Status: Accepted
- Decision: Introduce a dedicated availability aggregation layer (`availability` module) that computes location/category availability from existing marketplace signals (tradie supply, quote activity, acceptance ratio, completion ratio) and maps scores to `high`/`medium`/`low`.
- Rationale: Improves customer expectation-setting and marketplace transparency without introducing opaque predictive models.
- Impact: Public discovery and guest posting flows can show availability indicators when `tradie_availability_heatmap` is enabled, and gracefully hide these surfaces when disabled.

### DEC-045: Maintenance planning is property-aware, deterministic, and advisory-first
- Status: Accepted
- Decision: Introduce a dedicated `maintenance` module with property profiles and generated maintenance tasks, using deterministic rule templates plus transparent property-aware adjustments (for example older homes and coastal checks).
- Rationale: Proactive maintenance improves homeowner engagement and creates repeat marketplace demand without relying on opaque recommendation logic.
- Impact: Customer maintenance timeline workflows are available behind `ai_maintenance_planner`, and recommendations remain editable/advisory while core job-posting flows continue independently.
