# Step Prompts

## 1. Introduction
This document defines the full implementation roadmap for building the TradieConnect MVP.

Each roadmap step will later be expanded into a detailed coding prompt with explicit execution instructions.

Agents must follow this roadmap sequentially. Steps should not be skipped or reordered unless the documentation is formally updated and the change is logged.

## 2. Development Philosophy
TradieConnect development follows these principles:
- small, incremental steps
- documentation-first execution
- architecture-driven implementation
- strict MVP scope control
- clarity and maintainability over complexity
- conversion-aware UX quality from early steps

Agent execution rules:
- review relevant documentation before implementing
- implement the smallest possible logical step
- avoid feature creep and unrelated changes
- update `CHANGELOG.md` for every completed step
- update `docs/changelog/decision-log.md` when architectural or workflow decisions are introduced or changed

## 3. Implementation Phases
### Phase 1 — Repository & Infrastructure Setup
Establish the monorepo, baseline frontend/backend skeletons, and local development infrastructure.

### Phase 2 — Platform Foundations
Implement shared platform capabilities required before core marketplace operations.

### Phase 3 — Marketplace Core
Build the end-to-end customer-to-tradie marketplace loop: jobs, matching, quotes, and reviews.

### Phase 4 — Marketplace Governance
Implement admin controls required to keep marketplace quality, trust, and operations stable.

### Phase 5 — Stabilization, Conversion, and Launch Readiness
Harden reliability and UX, then implement conversion-critical redesign and final launch checks.

## 4. Step-by-Step Roadmap

### Phase 1 — Repository & Infrastructure Setup

#### Step 01 — Monorepo bootstrap
Purpose:
- Initialize the full-stack monorepo structure.

High-level implementation:
- Create `frontend` (Next.js frontend workspace).
- Create `backend` (Golang backend workspace).
- Add environment configuration templates and loading conventions.
- Set up Docker Compose baseline for local services.
- Update base README entries for setup and project navigation.

#### Step 02 — Frontend foundation
Purpose:
- Create the base frontend application.

High-level implementation:
- Initialize Next.js with TypeScript.
- Configure Tailwind CSS.
- Configure shadcn/ui baseline.
- Build base layout shell and navigation.
- Define route groups for public/customer/tradie/admin.
- Add API client foundation aligned with backend conventions.

#### Step 03 — Backend foundation
Purpose:
- Create the base Golang API service.

High-level implementation:
- Initialize Go module and application entrypoint.
- Set up HTTP server and router structure.
- Add middleware scaffolding (request id, logging, recovery, auth hooks).
- Add centralized configuration management.
- Implement health endpoint and baseline structured logging.

#### Step 04 — Database foundation
Purpose:
- Prepare database connectivity and migration system.

High-level implementation:
- Establish PostgreSQL connection management.
- Introduce migration tooling and execution workflow.
- Add initial schema utility patterns.
- Implement database health checks.

### Phase 2 — Platform Foundations

#### Step 05 — Authentication system
Purpose:
- Allow users to create accounts and log in.

High-level implementation:
- Implement user and role foundations.
- Add JWT-based authentication flow.
- Add auth middleware and protected route enforcement.
- Build frontend authentication pages and token/session handling.

#### Step 06 — Categories system
Purpose:
- Define service categories.

High-level implementation:
- Implement category entity and persistence layer.
- Add admin CRUD for categories.
- Add public category listing endpoints.
- Build frontend category browsing pages.

#### Step 07 — Tradie onboarding
Purpose:
- Allow tradies and service businesses to create profiles.

High-level implementation:
- Implement tradie and business profile flows.
- Add service area management.
- Add tradie-category mapping.
- Build tradie dashboard onboarding views.

#### Step 08 — Customer profiles
Purpose:
- Allow customers to manage accounts.

High-level implementation:
- Implement customer profile entity and APIs.
- Build customer profile UI and update flows.
- Add customer dashboard base experience.

### Phase 3 — Marketplace Core

#### Step 09 — Job posting system
Purpose:
- Allow customers to create structured job requests.

High-level implementation:
- Implement job entity and lifecycle baseline.
- Build guided job creation form.
- Add customer job listing and detail pages.
- Add backend job creation and retrieval APIs.

#### Step 10 — Matching engine v1
Purpose:
- Match jobs to relevant tradies using rules.

High-level implementation:
- Implement category-based matching.
- Implement service area filtering.
- Add simple deterministic ranking logic.
- Persist and expose matched lead visibility.

#### Step 11 — Quote system
Purpose:
- Allow tradies to send quotes.

High-level implementation:
- Implement quote entity and quote lifecycle.
- Add tradie quote submission flow.
- Add customer quote comparison interface.
- Implement accept/reject behavior and state transitions.

#### Step 12 — Review system
Purpose:
- Allow customers to review tradies.

High-level implementation:
- Implement review entity and APIs.
- Add rating aggregation behavior.
- Add customer review submission flow.
- Add admin review moderation controls.

### Phase 4 — Marketplace Governance

#### Step 13 — Admin tools
Purpose:
- Allow platform administrators to manage the marketplace.

High-level implementation:
- Implement user management controls.
- Implement tradie verification operations.
- Implement job moderation operations.
- Implement review moderation operations.
- Implement category management and featured listing controls.

### Phase 5 — Stabilization, Conversion, and Launch Readiness

#### Step 14 — Search improvements
Purpose:
- Improve tradie discovery.

High-level implementation:
- Add location filters.
- Add rating filters.
- Add category filter refinements.

#### Step 15 — UI polish
Purpose:
- Improve user experience.

High-level implementation:
- Improve loading states.
- Improve error states.
- Improve empty states.
- Improve responsive behavior in core flows.

#### Step 16 — Security and validation hardening
Purpose:
- Improve reliability and abuse resistance.

High-level implementation:
- Strengthen request and domain validation.
- Add rate limiting protections.
- Enforce consistent API error behavior across modules.
- Harden authorization and input sanitization.

#### Step 17 — UX redesign and guest-first conversion flows
Purpose:
- Implement conversion-focused UX redesign and guest-first onboarding before demo seeding/final readiness.

High-level implementation:
- Redesign homepage as conversion-first experience (hero, CTA split, trust, featured sections).
- Implement dedicated "For Tradies" landing flow.
- Implement guest-first customer multi-step job wizard.
- Implement guest-first tradie/business onboarding wizard.
- Implement preview/demo dashboard experiences for anonymous users.
- Ensure account creation/linking occurs near end of guided flows.

#### Step 18 — Seed data
Purpose:
- Prepare demo environment.

High-level implementation:
- Add sample tradies.
- Add sample jobs.
- Add sample reviews.
- Provide repeatable local seed execution process.

#### Step 19 — MVP readiness review
Purpose:
- Verify system readiness.

High-level implementation:
- Validate documentation and implementation alignment.
- Run API contract and behavior checks.
- Run UI flow and usability checks.
- Validate MVP feature checklist and launch criteria.

## Usage Note
Each step listed here should be executed as an individual implementation request that follows the agent response format defined in `docs/prompts/agent-master-context.md`.
