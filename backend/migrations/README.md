# Backend Migrations

TradieConnect uses `golang-migrate` for SQL migrations.

## Why golang-migrate
- Widely used in Go production services.
- Uses plain SQL up/down files that are easy to review in code review.
- Works well with modular monolith projects where schema evolves incrementally.

## Run Migrations
From the repository root:

```bash
make migrate-up
make migrate-down
```

From the `backend` directory directly:

```bash
go run ./scripts/migrate -direction up
```

Rollback all migrations:

```bash
go run ./scripts/migrate -direction down
```

Run a limited number of steps:

```bash
go run ./scripts/migrate -direction up -steps 1
```

## Creating New Migrations
Add paired files in this folder with an ordered prefix:

- `000002_<name>.up.sql`
- `000002_<name>.down.sql`

## Notes
- Migration files must be forward-only and small.
- Business-domain schema changes should be introduced in feature steps.
- Step 03/04 includes bootstrap schema + migration tooling foundation.
- Step 05 introduces auth schema (`users`, `roles`, `user_roles`) and default role seed data.
- Step 06 introduces categories schema (`categories`) and initial public category seed data.
- Step 07 introduces tradie onboarding schema (`tradie_profiles`, `tradie_categories`, `service_areas`).
- Step 08 introduces customer profile schema (`customer_profiles`).
- Step 09 introduces job posting schema (`jobs`, `job_images`).
- Step 10 introduces matching schema (`job_matches`).
- Step 11 introduces quote schema (`quotes`).
- Step 12 introduces review schema (`reviews`).
- Step 13 introduces admin governance schema (`tradie_profiles.verification_status`, `tradie_profiles.is_featured`, `admin_actions`).
- Feature-flag governance introduces `feature_flags` for admin-controlled runtime capability toggles.
- Step 23 introduces home maintenance planner schema (`property_profiles`, `maintenance_tasks`) and feature flag key (`ai_maintenance_planner`).
