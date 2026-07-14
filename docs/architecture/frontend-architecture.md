# Frontend Architecture

## Frontend Stack
- Next.js (App Router)
- TypeScript
- Tailwind CSS
- shadcn/ui component primitives
- React Hook Form
- Zod
- TanStack Query

## Frontend Experience Direction
The frontend must deliver a premium but simple marketplace UX with a conversion-first structure.

Design direction:
- dark blue + white primary theme
- strong CTA hierarchy
- guided flows over long forms
- mobile-first layouts
- low-cognitive-load interaction patterns

## Application Structure (frontend)
```text
frontend/src/
├── app/
│   ├── (public)/
│   ├── (auth)/
│   ├── (customer)/
│   ├── (tradie)/
│   ├── (admin)/
│   ├── start-job/         # guest-first customer guided flow
│   ├── join-tradie/       # guest-first tradie/business guided flow
│   ├── for-tradies/       # tradie conversion landing page
│   └── preview/           # non-auth demo/preview experiences
├── components/
│   ├── ui/
│   ├── forms/
│   ├── layout/
│   ├── navigation/
│   ├── onboarding/
│   └── preview/
├── lib/
│   ├── api/
│   ├── auth/
│   ├── flow/
│   └── utils/
├── hooks/
└── styles/
```

## Route Groups
### Public routes (`(public)`)
- `/` (conversion-focused homepage)
- `/categories`
- `/tradies`
- `/tradies/[id]`
- `/for-tradies` (dedicated supply landing page)
- `/start-job` (guest-first customer wizard)
- `/join-tradie` (guest-first tradie onboarding)
- `/preview/customer-dashboard`
- `/preview/tradie-dashboard`
- `/preview/business-dashboard`

### Auth routes (`(auth)`)
- `/auth/login`
- `/auth/register`

### Customer routes (`(customer)`)
- `/customer/dashboard`
- `/customer/profile`
- `/customer/jobs/*`
- `/customer/home-maintenance`

### Tradie routes (`(tradie)`)
- `/tradie/dashboard`
- `/tradie/profile`
- `/tradie/matches/*`
- `/tradie/leads`
- `/tradie/leads/[id]`

### Admin routes (`(admin)`)
- `/admin/dashboard`
- `/admin/users`
- `/admin/tradies`
- `/admin/jobs`
- `/admin/jobs/[id]/matches`
- `/admin/reviews`
- `/admin/categories`
- `/admin/feature-flags`

## Layout System
- `Navbar` shared across public marketing/discovery pages.
- `PageContainer` defines consistent responsive width and spacing.
- `DashboardLayout` composes sidebar + header + main content for role portals.
- `OnboardingLayout` (new) should support progress header + step content + CTA footer.
- `PreviewLayout` (new) should clearly label sample/demo data mode.

## Component Strategy
- `components/ui`: base primitives (`Button`, `Input`, `Card`, badge/tokens).
- `components/forms`: field and form primitives.
- `components/forms/LocationAutocompleteInput`: provider-driven AU suburb/postcode suggestions with one-postcode-many-suburbs behavior and suburb/postcode-first search.
- `components/forms/JobTypeAutocompleteInput`: category-aware service/job-type suggestions.
- `components/layout`: shared page shells and section wrappers.
- `components/navigation`: nav, role nav, CTA nav, and theme mode toggle.
- `components/onboarding`: step indicators, wizard panels, summary/review steps.
- `components/preview`: sample metrics cards, example tables, placeholder charts.
- `components/quotes`: comparison cards/badges/table for customer quote decisioning.
- `components/leads`: lead score cards, reason list, priority badges, and score breakdown visualizations for tradie lead prioritization.
- `components/imagediagnosis`: image uploader + diagnosis result UI for job creation flows.
- `components/availability`: availability badges, indicators, map/grid cards, and category/location summaries.
- `components/maintenance`: maintenance dashboard cards, timeline, task status/reminder badges.

## Form and Validation Strategy
- React Hook Form + Zod for all interactive forms.
- Multi-step flows validate per-step and final-submit payload.
- Inline feedback and disabled-submit states are mandatory.
- Guest flows must preserve draft state across steps.

## State and Data Fetching Strategy
- TanStack Query at app root.
- API calls centralized in `lib/api`.
- Flow state helpers in `lib/flow` for wizard progression and draft persistence.
- Auth/session handling in `lib/auth`.
- Feature-flag state loaded at app root (`FeatureFlagsProvider`) and consumed through shared hooks so optional UI sections stay centralized and consistent.

## API Communication Pattern
- Base URL via `NEXT_PUBLIC_API_BASE_URL`.
- Consistent client helpers for GET/POST/PUT/DELETE.
- Guest flow APIs should use temporary flow tokens or draft IDs where required.
- Quote comparison API:
  - `GET /api/v1/jobs/{job_id}/quote-comparison`
  - frontend must gracefully fallback to basic quote list/cards when feature is disabled.
- Image diagnosis API:
  - `POST /api/v1/jobs/image-diagnosis` (multipart upload)
  - frontend should show diagnosis loading/results when enabled and fallback helper copy when unavailable.
- Lead matching APIs:
  - `GET /api/v1/jobs/{job_id}/lead-matches`
  - `GET /api/v1/tradie/leads`
  - `GET /api/v1/tradie/leads/{id}`
  - optional admin debug view via `GET /api/v1/admin/jobs/{job_id}/lead-matches`
  - frontend must hide advanced lead scoring presentation when `smart_lead_matching` is disabled.
- Availability APIs:
  - `GET /api/v1/availability/categories`
  - `GET /api/v1/availability/suburbs`
  - `GET /api/v1/availability`
  - frontend must hide availability indicators/heatmap widgets when `tradie_availability_heatmap` is disabled.
- Maintenance planner APIs:
  - `POST /api/v1/properties`
  - `GET /api/v1/properties/{id}`
  - `POST /api/v1/properties/{id}/generate-maintenance-plan`
  - `GET /api/v1/properties/{id}/maintenance-tasks`
  - `POST /api/v1/maintenance/{task_id}/complete`
  - frontend must hide maintenance planner surfaces when `ai_maintenance_planner` is disabled.

## Route Protection Strategy
- Customer/tradie/admin routes require auth guard on frontend.
- Role mismatch redirects to relevant allowed destination.
- Backend remains final source of authorization truth.

## UX Quality Requirements (Frontend)
- Every major data screen has loading/empty/error states.
- CTA hierarchy must be visible without deep scroll on key landing pages.
- Accessibility basics (labels, focus, keyboard) are required.
- Mobile usability is required for onboarding and discovery journeys.
- Light/dark mode must be supported without breaking hierarchy or readability.
- Quote comparison should surface recommended/best-value/top-rated signals with fast scanability.
- Photo diagnosis should keep category selection editable and clearly marked as advisory.
- Tradie leads view should surface score, priority, and reason breakdown in an easy-to-scan hierarchy.
- Tradie discovery and guest job-posting flows should surface availability indicators (high/medium/low) with clear color coding and graceful fallback when unavailable.
- Customer home-maintenance experience should show a clear month-based timeline with readable task status (upcoming/completed/overdue) and direct links to relevant tradie discovery filters.
