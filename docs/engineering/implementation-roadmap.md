# Implementation Roadmap

## Roadmap Objective
Deliver TradieConnect MVP in controlled phases that validate marketplace quality and guest-first conversion with strong UX clarity.

## Phase 1: Documentation Foundation
Purpose:
- establish complete project brain and implementation standards before coding.

Outputs:
- business, product, requirements, architecture, and engineering docs
- changelog and decision log baseline

## Phase 2: Monorepo Bootstrap
Purpose:
- set up repository foundations for frontend and backend work.

Outputs:
- `frontend` and `backend` scaffolds
- Docker Compose local environment
- base lint/test/format scripts

## Phase 3: Frontend Foundation
Purpose:
- establish UI shell and route groups.

Outputs:
- Next.js app structure for public/customer/tradie/admin
- shared layout, design tokens, base components

## Phase 4: Backend Foundation
Purpose:
- establish modular monolith scaffolding and core platform services.

Outputs:
- module skeletons
- DB connection and migration framework
- API middleware (auth, validation, logging, error mapping)

## Phase 5: Authentication
Purpose:
- enable secure user identity and role-based access.

Outputs:
- registration/login
- role authorization for customer/tradie/admin

## Phase 6: Categories
Purpose:
- provide category taxonomy used across discovery, jobs, and matching.

Outputs:
- category CRUD (admin)
- public category listing endpoints and UI consumption

## Phase 7: Tradie Onboarding
Purpose:
- onboard tradies/businesses and establish trust baseline.

Outputs:
- tradie profile setup
- service areas and categories mapping
- manual verification workflow for admins

## Phase 8: Customer Jobs
Purpose:
- capture structured demand from customers.

Outputs:
- guided job creation
- job lifecycle management for customer and admin views

## Phase 9: Matching Engine
Purpose:
- connect jobs to relevant tradies with deterministic rules.

Outputs:
- rules-based matching service
- lead visibility controls and distribution limits

## Phase 10: Quotes
Purpose:
- enable provider responses and customer decision-making.

Outputs:
- quote submission lifecycle
- customer quote comparison and selection

## Phase 11: Reviews
Purpose:
- close trust loop after completion.

Outputs:
- review submission by customers
- moderation controls for admins

## Phase 12: Admin Tools
Purpose:
- ensure marketplace quality and operational control.

Outputs:
- user/job/review moderation surfaces
- featured listing management
- admin audit actions

## Phase 13: Discovery and UX Hardening
Purpose:
- make marketplace discovery and day-to-day UX practical and trustworthy.

Outputs:
- tradie search and filtering improvements
- loading/empty/error polish across major pages
- responsive and accessibility baseline improvements

## Phase 14: Security and Validation Hardening
Purpose:
- reduce abuse risk and improve reliability before conversion redesign rollout.

Outputs:
- stronger validation and sanitization
- role enforcement and rate limiting
- consistent API error/security behavior

## Phase 15: Conversion Redesign and Guest-First Onboarding
Purpose:
- implement pre-launch UX redesign focused on activation and onboarding completion.

Outputs:
- conversion-focused homepage redesign
- dedicated tradie/business landing page
- guest-first customer multi-step job wizard
- guest-first tradie/business onboarding wizard
- preview/demo experiences for non-logged-in users

## Phase 16: Seed Data and Demo Environment
Purpose:
- prepare realistic demo and stakeholder walkthrough environment.

Outputs:
- seeded customers, tradies, jobs, matches, quotes, reviews
- repeatable seed/reset workflow

## Phase 17: MVP Readiness Review
Purpose:
- verify readiness for pilot launch.

Outputs:
- documentation/code alignment review
- API and UI flow verification
- admin-controlled feature flag governance for optional/advanced capabilities
- launch checklist completion with known-risk list
- repeatable readiness command (`make readiness`) and review artifact (`docs/engineering/mvp-readiness-review.md`)
