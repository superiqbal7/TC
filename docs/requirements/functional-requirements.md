# Functional Requirements

## Purpose
Define concrete MVP capabilities with access and validation expectations.

## Public Features
### FR-PUB-001: Conversion-focused homepage
- Feature: Homepage must present customer and tradie primary CTAs, trust signals, and role entry points.
- Access: Public.
- Validation: Content sections and CTA targets must render for anonymous users.

### FR-PUB-001A: Popular jobs and resource sections
- Feature: Homepage must expose popular job cards and resource/cost-guide cards to support discovery and conversion.
- Access: Public.
- Validation: Cards must route to valid internal destinations or explicit placeholders.

### FR-PUB-002: Public category browsing
- Feature: Display service categories and entry points to discovery/wizards.
- Access: Public.
- Validation: Invalid category identifiers return `404`.

### FR-PUB-003: Public tradie listing with search/filter
- Feature: Browse tradies with category/location/rating/verification filters.
- Access: Public.
- Validation: Invalid filter values return `400`.

### FR-PUB-003A: Public job-type and location autocomplete
- Feature: Public entry inputs must support job-type suggestion and Australian suburb/postcode autocomplete.
- Access: Public.
- Validation: Suggestions must be selectable and map to structured state used by wizards.

### FR-PUB-004: Public tradie profile view
- Feature: Show public tradie profile, service areas, rating summary, and published reviews.
- Access: Public.
- Validation: Only public-visible tradies are returned.

### FR-PUB-005: Preview/demo experiences
- Feature: Show sample customer/tradie/business dashboard previews for non-logged-in users.
- Access: Public.
- Validation: Preview endpoints use synthetic/sample data only.

## Authentication
### FR-AUTH-001: Account registration
- Feature: Register customer/tradie accounts directly.
- Access: Public.
- Validation: Unique email and password policy enforced.

### FR-AUTH-002: Login and token issuance
- Feature: Authenticate users and issue JWT token.
- Access: Public.
- Validation: Invalid credentials return `401`.

### FR-AUTH-003: Role-based authorization
- Feature: Enforce access for customer/tradie/admin routes.
- Access: Authenticated users.
- Validation: Unauthorized/forbidden operations return `401`/`403`.

## Guest-First Conversion Features
### FR-GST-001: Guest customer flow start
- Feature: Guest can start job wizard from homepage without pre-login.
- Access: Public.
- Validation: Wizard start context must be created without requiring account.

### FR-GST-002: Guest customer flow completion
- Feature: Guest can submit final job after contact capture; system creates/links account.
- Access: Public until final submit.
- Validation: Contact checkpoint required before submission; idempotent account-link behavior.

### FR-GST-002A: Customer wizard step coverage
- Feature: Guided customer flow includes service need, category, timing, property type, details, photo placeholder, location, contact, and confirmation.
- Access: Public until final submit.
- Validation: Required fields enforced per-step before progression.

### FR-GST-003: Guest tradie flow start
- Feature: Guest can start tradie/business onboarding from dedicated landing page.
- Access: Public.
- Validation: Initial onboarding draft saved without auth requirement.

### FR-GST-004: Guest tradie flow completion
- Feature: Tradie/business onboarding completion creates/links account and transitions to dashboard/onboarding completion state.
- Access: Public until final submit.
- Validation: Required onboarding fields must pass validation before completion.

### FR-GST-004A: Tradie location guidance
- Feature: Tradie onboarding must provide location-assisted setup for business base and primary service area.
- Access: Public until final submit.
- Validation: Selected location values must map cleanly to service-area fields.

## Customer Features
### FR-CUS-001: Guided multi-step job creation
- Feature: Job creation is step-based and structured.
- Access: Guest start + customer authenticated management.
- Validation: Required fields per step; final payload validation on submit.

### FR-CUS-002: Customer job management
- Feature: Customer views and manages own jobs.
- Access: Customer.
- Validation: Ownership enforced at backend.

### FR-CUS-003: Quote comparison and selection
- Feature: Customer compares quotes and accepts/rejects.
- Access: Customer.
- Validation: Quote must belong to customer-owned job.

### FR-CUS-004: Review submission
- Feature: Customer can submit one review for completed engagement.
- Access: Customer.
- Validation: Completed-job eligibility and duplicate review prevention.

## Tradie / Business Features
### FR-TRA-001: Tradie profile management
- Feature: Manage profile, categories, service areas.
- Access: Tradie.
- Validation: Category IDs and service-area schema validation required.

### FR-TRA-002: Lead access control
- Feature: View matched leads.
- Access: Verified tradie.
- Validation: Unverified tradies blocked from production leads.

### FR-TRA-003: Quote submission
- Feature: Submit quote for eligible matched job.
- Access: Tradie.
- Validation: Job-match ownership and open-job checks enforced.

### FR-TRA-004: Tradie onboarding UX support
- Feature: Guided onboarding steps with completion progress.
- Access: Guest/tradie flow.
- Validation: Step progression rules and required field checks.

## Job Management
### FR-JOB-001: Job lifecycle states
- Feature: Jobs transition through MVP states.
- Access: Customer/tradie/admin according to ownership and role.
- Validation: Invalid transitions return `409`.

### FR-JOB-002: Job draft progression for wizards
- Feature: Multi-step flows can maintain draft progress before final submit.
- Access: Guest/customer flow.
- Validation: Draft data must not be treated as public posted job until final submit.

## Matching
### FR-MAT-001: Deterministic matching
- Feature: Match based on category + service area + verification.
- Access: System/internal.
- Validation: Matching only for valid open jobs.

### FR-MAT-002: Lead distribution constraints
- Feature: Deterministic candidate ordering and distribution limits.
- Access: System/internal.
- Validation: Duplicate/invalid matches prevented.

## Quotes
### FR-QUO-001: Quote lifecycle
- Feature: Manage quote statuses (`submitted`, `accepted`, `rejected`, `withdrawn`).
- Access: Customer/tradie/admin.
- Validation: Status authority by role and ownership.

## Reviews
### FR-REV-001: Rating and review capture
- Feature: Submit rating and review for completed jobs.
- Access: Customer.
- Validation: Rating range and eligibility checks.

### FR-REV-002: Moderation
- Feature: Admin can hide/publish reviews.
- Access: Admin.
- Validation: Moderation actions require admin authorization and audit logging.

## Admin Management
### FR-ADM-001: Tradie verification workflow
- Feature: Verify/reject tradies.
- Access: Admin.
- Validation: Target existence and status transition checks.

### FR-ADM-002: Featured listing control
- Feature: Feature/unfeature tradie listings.
- Access: Admin.
- Validation: Admin authorization and audit logging.

### FR-ADM-003: Governance visibility
- Feature: Admin dashboard shows key marketplace/governance summaries.
- Access: Admin.
- Validation: Admin-only access.

### FR-ADM-004: Feature flag governance
- Feature: Admin can list and toggle optional/advanced capabilities (AI planner, guest flows, demo previews, theme switcher, advanced discovery aids) from one control surface.
- Access: Admin.
- Validation: Flag updates must be audited and must not break core marketplace flows when disabled.

## Category Management
### FR-CAT-001: Category CRUD
- Feature: Create/update/delete categories via admin area.
- Access: Admin.
- Validation: Unique name/slug and safe deletion behavior.
