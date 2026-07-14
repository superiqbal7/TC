# Development Workflow

## Workflow Goal
Enable consistent agent-assisted development with incremental delivery and strong traceability.

## Step-by-Step Delivery Model
1. Confirm current step goal and boundaries.
2. Read existing related docs before implementation.
3. Implement only the requested scope.
4. Validate behavior and run relevant checks/tests.
5. Update documentation for any changed behavior.
6. Update changelog and decision log when applicable.
7. Summarize what changed and propose next logical step.

## Small-Step Rule
- Work in small, reviewable increments.
- Avoid bundling unrelated changes.
- Defer non-essential improvements unless explicitly requested.

## Documentation Update Rule
- Product, requirements, architecture, and engineering docs are source-of-truth artifacts.
- If implementation diverges from docs, update docs in the same step.
- Do not merge behavior changes that leave docs stale.

## Changelog Rule
- Every completed step updates `CHANGELOG.md` under `Unreleased`.
- Entries must describe what changed and where.

## Decision Log Rule
Update `docs/changelog/decision-log.md` when:
- introducing architectural choices
- changing core business/product constraints
- defining engineering conventions with long-term impact

Each decision entry should include:
- decision id/title
- status
- rationale
- implementation impact

## Agent Collaboration Guidelines
- Start with repository context inspection before making changes.
- Prefer practical implementation over speculative design.
- Keep outputs explicit so next agent can continue without ambiguity.
- End each step with one recommended next step.
