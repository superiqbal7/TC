# Agent Master Context

## 1. Project Overview
### Project Name
TradieConnect

### What the Platform Does
TradieConnect is a marketplace platform that connects customers with tradies and service businesses.

Customers can:
- browse tradies
- create structured job requests
- receive quotes
- compare quotes
- leave reviews

Tradies can:
- create profiles
- define categories
- define service areas
- receive leads
- submit quotes

Admins can:
- manage users
- verify businesses
- moderate jobs
- moderate reviews
- manage categories
- feature businesses

This repository contains the full-stack MVP implementation and its governing documentation.

## 2. Repository Structure
Monorepo layout:

```text
tradieconnect/
├── .github/       # GitHub workflows and repository automation
├── backend/       # Golang backend application
├── frontend/      # Next.js frontend application
├── docs/          # Project brain and implementation guidance
├── scripts/       # Development and automation scripts
└── tmp/           # Temporary local workspace artifacts
```

Directory purpose:
- `frontend`: user-facing frontend for public, customer, tradie, and admin experiences.
- `backend`: REST backend implementing business rules and data access.
- `docs`: source-of-truth documentation for product, requirements, architecture, and engineering practices.
- `scripts`: repeatable developer workflows and repo automation helpers.
- `tmp`: temporary local workspace files that are not part of source code.

## 3. Technology Stack
### Frontend
- Next.js
- TypeScript
- Tailwind CSS
- shadcn/ui

### Backend
- Golang

### Database
- PostgreSQL

### Local Development
- Docker Compose

### Architecture
- Modular monolith backend
- Single Next.js frontend application

Why these choices:
- high development speed for MVP delivery
- clear boundaries with maintainable module structure
- strong type safety and consistency across frontend/backend contracts
- low operational complexity for early-stage validation

## 4. Documentation as Source of Truth
All coding work must follow documentation under:
- `docs/business`
- `docs/product`
- `docs/requirements`
- `docs/architecture`
- `docs/engineering`

Required behavior for agents:
- read relevant documents before implementation
- align implementation with documented scope and architecture
- if docs and implementation conflict:
1. identify the conflict explicitly
2. propose clarification
3. update documentation when approved or required by the step

## 5. Coding Principles
### Frontend Principles
- TypeScript everywhere.
- Component-driven architecture.
- Thin pages with focused orchestration.
- Reusable UI components before custom duplication.
- Form validation aligned with backend rules.
- Responsive UI for mobile and desktop.
- Clear and minimal state handling.

### Backend Principles
- Idiomatic Go.
- Thin handlers.
- Business logic in services.
- Database access isolated in repositories.
- Clear, explicit error handling.
- Structured logging for diagnostics and auditability.
- Modular domain-aligned structure.

### Global Rules
- No unnecessary frameworks.
- No hidden global state.
- No complex abstractions for MVP.
- Prefer clarity over cleverness.

## 6. Implementation Discipline
Agents must follow this sequence for every implementation step:
1. Implement the smallest logical step.
2. Review relevant documentation before coding.
3. Keep changes scoped to the requested step only.
4. Explain changes clearly after coding.

Every step response must include:
- goal of the step
- design explanation
- files added or changed
- how to run or test

Agents must not implement unrelated features.

## 7. Documentation Update Rules
When meaningful implementation changes are introduced, update:
- `CHANGELOG.md`
- `docs/changelog/decision-log.md`
- relevant documentation files under `docs/`

Rule:
- code and documentation must not diverge significantly
- any architectural, scope, or workflow shift must be documented in the same step

## 8. GitHub Workflow Rules
### Branch Strategy
- `main`
- `develop`
- feature branches

Example feature branch names:
- `feature/auth-system`
- `feature/job-posting`
- `feature/matching-engine`

### Commit Style Examples
- `feat: add job creation endpoint`
- `fix: correct quote validation`
- `docs: update architecture docs`
- `chore: improve local dev setup`

### Pull Request Expectations
- keep PRs small
- keep PRs focused
- include clear explanation of scope and reasoning
- include documentation/changelog updates where required

## 9. Agent Behavior Rules
Agents must:
- read documentation first
- follow documented architecture
- respect MVP scope
- avoid over-engineering
- explain reasoning for decisions
- update docs when behavior or decisions change

Agents must NOT:
- rewrite large parts of the system without explanation
- add unrelated dependencies
- ignore documented architecture
- build features outside MVP scope

## 10. Implementation Strategy
Development proceeds in small phases:
1. monorepo bootstrap
2. frontend foundation
3. backend foundation
4. authentication
5. categories
6. tradie onboarding
7. customer jobs
8. matching engine
9. quotes
10. reviews
11. admin tools
12. MVP polish

Each phase must be implemented in small, reviewable steps.

## 11. Agent Response Format
When implementing steps, each response should include:
- goal of the step
- design decisions
- code changes
- files added or modified
- testing instructions
- next suggested step

This response format is mandatory for consistency and handoff quality across agent sessions.
