# Product Requirements

## AI Maintenance Planner

### PR-AMP-001: Property profile storage
- The system must allow authenticated customers to store property profiles.
- Profile fields must include:
  - property type
  - bedrooms
  - bathrooms
  - year built
  - location

### PR-AMP-002: Maintenance plan generation
- The system must generate maintenance tasks for the next planning window based on property profile details.
- Task generation must be deterministic and explainable in MVP.

### PR-AMP-003: Rule-engine coverage
- The planner must support baseline rule templates by property type (for example house vs apartment).
- Rule output must include:
  - task type
  - recommended interval in months
  - next due date

### PR-AMP-004: Property-aware enhancements
- The planner must support deterministic property-aware enhancements, including:
  - increased inspection cadence for older properties
  - coastal-location corrosion checks
- Enhancements must remain advisory and transparent.

### PR-AMP-005: Task lifecycle actions
- The system must allow task completion updates.
- Completing a task must recalculate next due date from completion time and interval.

### PR-AMP-006: API contract
- The system must expose planner APIs:
  - `POST /api/v1/properties`
  - `GET /api/v1/properties/{id}`
  - `POST /api/v1/properties/{id}/generate-maintenance-plan`
  - `GET /api/v1/properties/{id}/maintenance-tasks`
  - `POST /api/v1/maintenance/{task_id}/complete`
- Ownership checks must be enforced server-side.

### PR-AMP-007: Reminder-ready architecture
- The planner data model must remain compatible with future reminders (email/app/SMS).
- MVP only requires schedule calculation and task lifecycle persistence.

### PR-AMP-008: Feature flag control
- AI Maintenance Planner must be controlled by:
  - `ai_maintenance_planner`
- When disabled:
  - planner endpoints must not generate recommendations
  - frontend planner surfaces must remain hidden.

## Tradie Availability Heatmap

### PR-TAH-001: Category/location availability calculation
- The system must calculate availability indicators per category and location.
- Initial grouping dimensions for MVP:
  - suburb
  - postcode
- Availability output must include:
  - `availability_score` (0-100)
  - `availability_level` (`high`, `medium`, `low`)

### PR-TAH-002: Deterministic scoring model
- The system must compute deterministic availability score components using practical marketplace signals:
  - active tradie count
  - recent quote activity
  - lead acceptance ratio
  - recent completion ratio
- Scoring logic must be explainable and deterministic (no opaque prediction model in MVP).

### PR-TAH-003: Availability levels
- The system must map score to levels:
  - score `> 70` -> `high`
  - score `40-70` -> `medium`
  - score `< 40` -> `low`

### PR-TAH-004: Public APIs for visualization
- The system must expose heatmap-ready APIs:
  - `GET /api/v1/availability/categories`
  - `GET /api/v1/availability/suburbs`
  - `GET /api/v1/availability`
- APIs must support category/location filtering and return signal counts needed by frontend cards/badges.

### PR-TAH-005: Feature flag control
- Tradie Availability Heatmap must be controlled by:
  - `tradie_availability_heatmap`
- When disabled:
  - availability APIs return disabled/empty payloads without breaking core flows
  - frontend hides availability UI surfaces.

### PR-TAH-006: Failure fallback behavior
- If availability analysis fails at runtime:
  - tradie discovery and job posting flows must continue normally
  - frontend should hide heatmap widgets and keep the rest of the page usable.

## Smart Lead Matching

### PR-SLM-001: Candidate suitability evaluation
- The system must evaluate tradie suitability for a new/open job.
- Inputs must include category and location fit at minimum.
- Access: internal matching flow, tradie lead views, admin governance views.

### PR-SLM-002: Deterministic fit scoring
- The system must compute deterministic lead-fit scores (0-100) using weighted rules.
- Initial transparent weights:
  - category fit: 35
  - location fit: 25
  - rating: 15
  - response speed: 10
  - availability: 10
  - verification: 5
- Validation: if some metrics are unavailable, scoring must degrade gracefully with documented fallback defaults.

### PR-SLM-003: Match reason and score breakdown
- The system must persist:
  - lead score
  - lead reason summary
  - score breakdown JSON
- The system must produce readable reason strings (for example: `strong category match`, `serves this postcode`).

### PR-SLM-004: Routing strategy
- On job creation (or rerun), the system must:
  - fetch candidate tradies
  - score candidates
  - sort by score descending
  - persist routing results
- Validation: routing must remain deterministic and explainable.

### PR-SLM-005: Tradie lead APIs
- The system must expose tradie lead endpoints:
  - `GET /api/v1/tradie/leads`
  - `GET /api/v1/tradie/leads/{id}`
- Responses must include score, reason, and score breakdown.

### PR-SLM-006: Customer and admin lead-match visibility
- The system must expose:
  - `GET /api/v1/jobs/{job_id}/lead-matches` for customer-owned jobs
  - `GET /api/v1/admin/jobs/{job_id}/lead-matches` for admin diagnostics
- Validation: ownership and role checks must be enforced server-side.

### PR-SLM-007: Feature flag fallback behavior
- Smart Lead Matching must be controlled by:
  - `smart_lead_matching`
- When disabled:
  - baseline deterministic matching flow must remain active
  - lead routing must continue without advanced score breakdown logic
- If advanced scoring fails at runtime:
  - job creation must not fail
  - system must fallback to baseline matching and continue flow.

## Smart Quote Comparison

### PR-SQC-001: Quote analysis for customer-owned jobs
- The system must analyze quotes submitted to a customer-owned job.
- Access: authenticated customer, only for own jobs.
- Validation: job ownership must be enforced in backend.

### PR-SQC-002: Deterministic quote scoring
- The system must compute a deterministic score (0-100) per quote using weighted factors:
  - price competitiveness
  - tradie rating
  - response speed
  - distance/service-area proximity
  - tradie completion rate (when available)
- Validation: scoring must be stable and explainable.

### PR-SQC-003: Insight labels
- The system must generate insight labels where applicable:
  - `Best Value`
  - `Fastest Response`
  - `Top Rated`
  - `Closest Tradie`
  - `Recommended`
- Validation: insight rules must be deterministic and documented.

### PR-SQC-004: Recommendation output
- The system must identify one `recommended_quote_id` from highest overall score.
- Validation: tie-breaking must be deterministic.

### PR-SQC-005: API contract
- The system must expose quote comparison endpoint:
  - `GET /api/v1/jobs/{job_id}/quote-comparison`
- Response must include per-quote scoring fields and insights when comparison is enabled.

### PR-SQC-006: Feature flag control
- Smart Quote Comparison must be controlled by feature flag key:
  - `smart_quote_comparison`
- When disabled, system must fall back to normal quote list behavior.

### PR-SQC-007: Customer UI behavior
- Frontend must display comparison-friendly quote UI with badges and clear recommendation highlight.
- Frontend must keep fallback simple list/cards when feature is disabled.
- Customer should understand decision options in under 5 seconds.

## Job Photo AI Diagnosis

### PR-JPD-001: Image upload support
- The system must accept image uploads for job diagnosis via multipart API.
- Allowed formats: `jpg`, `jpeg`, `png`, `webp`.
- Max file size: `10MB`.
- Validation: invalid type/oversize uploads must be rejected with clear error messages.

### PR-JPD-002: Secure image handling
- Uploaded files must be validated and stored through a storage abstraction layer.
- Storage paths must follow job-scoped structure:
  - `/uploads/jobs/{job_id}/images/`
- Validation: unsafe payloads must be rejected before storage.

### PR-JPD-003: AI diagnosis advisory output
- The system must analyze uploaded images and return:
  - `possible_issues[]`
  - `recommended_trades[]`
  - `confidence`
- Diagnosis output is advisory only and must remain editable by the customer.

### PR-JPD-004: Category/trade mapping
- The system must map diagnosis issues to marketplace category/trade recommendations.
- Mapping logic must be deterministic and maintainable for MVP.

### PR-JPD-005: API contract
- The system must expose:
  - `POST /api/v1/jobs/image-diagnosis`
- Response must include diagnosis suggestions and analysis metadata.

### PR-JPD-006: Feature flag control
- Job Photo AI Diagnosis must be controlled by:
  - `job_photo_ai_diagnosis`
- When disabled:
  - upload still succeeds
  - AI analysis is skipped
  - endpoint returns fallback response for manual continuation.

### PR-JPD-007: Frontend wizard integration
- Guest job flow and customer job creation flow must expose image upload + diagnosis results.
- UI must clearly show:
  - analysis loading state
  - possible issues
  - recommended trades
  - fallback guidance when analysis fails.
