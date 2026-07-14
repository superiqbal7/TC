# Non-Functional Requirements

## Security Basics
- Authentication required for protected endpoints.
- Authorization must be role-based and backend-enforced.
- Sensitive configuration comes from environment variables.
- Rate limiting and abuse controls are mandatory for critical write/auth endpoints.
- Preview/demo mode must never expose real user-private data.

## Maintainability
- Backend must follow modular monolith boundaries.
- Frontend must keep route/component boundaries clear (public/auth/customer/tradie/admin/onboarding/preview).
- Shared conventions and patterns must remain documented.
- Code and documentation must evolve together.
- Optional/advanced capabilities must be controlled through centralized feature-flag checks (no scattered hardcoded booleans).

## Modular Architecture
- Handlers thin, services orchestrate, repositories isolate persistence.
- Cross-module interactions happen through service interfaces.
- MVP remains a single deployable backend process.

## Code Readability
- Prefer explicit flows over abstraction-heavy patterns.
- Non-obvious behavior should include concise rationale comments.
- Guided flow state transitions must be straightforward and testable.

## API Consistency
- APIs versioned under `/api/v1`.
- Success/error envelopes remain consistent.
- Validation and authorization errors should be predictable across modules.

## Error Handling
- User-facing messages should be safe and actionable.
- Internal details and stack traces must not leak to clients.
- Validation responses should include field-level guidance.

## Logging and Auditability
- Structured logs for auth attempts, admin actions, and critical workflow events.
- Avoid logging sensitive input values.
- Admin moderation and verification actions must remain audit logged.

## Validation and Sanitization
- Validate payload schema at boundary and business invariants in service layer.
- Sanitize user-supplied text before persistence.
- Reject invalid state transitions with explicit conflict responses.

## UX and Conversion Quality
- Core landing pages and onboarding flows must be conversion-oriented.
- Critical CTAs must remain visible and clear on desktop and mobile.
- Guided flows must support low-digital-literacy users with simple step-by-step progression.
- Loading, empty, success, and error states are mandatory for major screens.

## Frontend Responsiveness
- Key pages must be usable on small screens without horizontal breakage.
- Multi-step forms must remain accessible on mobile viewports.
- Dashboard cards and tables should gracefully adapt/stack.

## Accessibility Baseline
- Form controls require labels and clear validation feedback.
- Keyboard navigation must work for primary navigation and form submission.
- Color contrast must remain readable under primary theme.

## Performance Expectations for MVP
- Homepage and onboarding start pages should load quickly on typical mobile connections.
- Filtering, dashboard summaries, and core job/quote reads should remain responsive for launch-scale data.
- Query design should avoid obvious N+1 patterns for high-traffic listing views.

## Testability
- Service-layer unit tests for critical business logic and eligibility rules.
- Tests for authz boundaries (owner-only and admin-only operations).
- Tests for rate limiting and sanitization behavior.
- Frontend form and route-guard behavior should be testable.

## Environment Configuration
- Local development supported via Docker Compose or hybrid local run.
- Environment variables documented with defaults and purpose.
- Security/rate-limit settings configurable without code changes.

## Documentation Requirements
- Product or flow changes require updates to product/requirements/architecture docs in the same step.
- Roadmap and step prompts must be updated when sequence changes.
- Material UX/conversion decisions must be recorded in decision log.

## Changelog Rules
- Every completed step updates `CHANGELOG.md`.
- Decision-level changes update `docs/changelog/decision-log.md`.
- Entries should be explicit, scoped, and traceable.
