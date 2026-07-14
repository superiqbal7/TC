# TradieConnect

TradieConnect is a guided marketplace platform connecting customers with tradies and service businesses.

## Project Overview
The MVP focuses on a rules-based marketplace loop:
- customers create structured job requests
- relevant tradies receive leads
- tradies submit quotes
- customers compare and select providers
- customers leave reviews after completion

## Repository Structure
```text
.
├── .github/                  # GitHub workflows and repository automation
├── backend/                  # Golang API service (modular monolith foundation)
├── frontend/                 # Next.js frontend application
├── docs/                     # Product, architecture, engineering, and prompt docs
├── scripts/                  # Development helper scripts
├── tmp/                      # Local temporary files
├── .env                      # Local environment values (not committed)
├── .env.example              # Environment template
├── .gitignore
├── .golangci.yml
├── AGENTS.md
├── docker-compose.yml
├── Makefile
└── README.md
```

## Environment Variables
Copy `.env.example` to `.env` and adjust values as needed.

### Database
- `POSTGRES_DB`: PostgreSQL database name
- `POSTGRES_USER`: PostgreSQL username
- `POSTGRES_PASSWORD`: PostgreSQL password
- `POSTGRES_HOST`: PostgreSQL host for local non-Docker runs (usually `localhost`)
- `POSTGRES_PORT`: PostgreSQL port (default `5432`)
- `POSTGRES_SSLMODE`: PostgreSQL SSL mode (default `disable`)
- `POSTGRES_MAX_OPEN_CONNS`: maximum open DB connections
- `POSTGRES_MAX_IDLE_CONNS`: maximum idle DB connections
- `POSTGRES_MAX_IDLE_TIME`: maximum idle connection lifetime

### Backend
- `APP_NAME`: API service name for logs/health responses
- `APP_ENV`: environment name (`local`, `staging`, `prod`)
- `LOG_LEVEL`: logger level (`debug`, `info`, `warn`, `error`)
- `API_PORT`: backend API port (default `8080`)
- `API_READ_TIMEOUT`: HTTP read timeout duration
- `API_WRITE_TIMEOUT`: HTTP write timeout duration
- `API_SHUTDOWN_TIMEOUT`: graceful shutdown timeout duration
- `CORS_ALLOWED_ORIGINS`: comma-separated allowed origins (use `*` locally)
- `SECURITY_CSP`: baseline Content Security Policy header for API responses
- `SECURITY_X_FRAME_OPTIONS`: clickjacking protection header
- `SECURITY_X_CONTENT_TYPE_OPTIONS`: MIME sniffing protection header
- `SECURITY_REFERRER_POLICY`: referrer policy header
- `SECURITY_X_XSS_PROTECTION`: legacy browser XSS header setting
- `RATE_LIMIT_ENABLED`: enable or disable in-memory API rate limiting
- `RATE_LIMIT_WINDOW`: rate-limit window duration (for example `1m`)
- `RATE_LIMIT_DEFAULT`: max requests per window for general endpoints
- `RATE_LIMIT_AUTH`: max requests per window for `/api/v1/auth/*`
- `RATE_LIMIT_WRITE`: max requests per window for write endpoints (POST/PUT/DELETE/PATCH)
- `RATE_LIMIT_ADMIN`: max requests per window for `/api/v1/admin/*`
- `JWT_SECRET`: signing key for JWT access tokens
- `JWT_EXPIRY`: access token expiry duration (for example `24h`)
- `AI_JOB_PLANNER_ENABLED`: enables external LLM classification for planner suggestions (`false` by default)
- `AI_API_BASE_URL`: OpenAI-compatible base URL for chat completions
- `AI_MODEL`: model name used by AI planner (for example `gpt-4o-mini`)
- `AI_API_KEY`: API key for the configured provider
- `AI_TIMEOUT`: outbound AI request timeout duration
- `UPLOADS_DIR`: local object-storage root for uploaded assets (default `tmp/uploads`)
- `UPLOADS_BASE_URL`: optional public base URL for uploaded assets (empty by default)

### Frontend
- `WEB_PORT`: frontend port (default `3000`)
- `NEXT_PUBLIC_API_BASE_URL`: frontend API URL (set automatically by `make frontend`)

## Local Development
### Quick demo setup (recommended)
```bash
make db-up
make demo-ready
```

Run backend and frontend in separate terminals:
```bash
make backend
make frontend
```

Open `http://localhost:3300` (or your `WEB_PORT`).

Demo credentials:
- Admin: `admin@tradieconnect.local` / `Admin@12345`
- Customer: `customer@tradieconnect.local` / `Customer@12345`
- Tradie: `tradie@tradieconnect.local` / `Tradie@12345`

`make demo-ready` now seeds an expanded demo catalog:
- 11 tradie profiles (verified, pending, and rejected states)
- 10 jobs across open/completed/cancelled states
- seeded matches, quotes, and reviews for customer/tradie/admin UI flows

To fully refresh demo data from scratch:
```bash
make demo-reset
```

## Conversion UX Demo Flows
After running frontend + backend, validate the new guest-first and preview experiences:

- Homepage: `http://localhost:${WEB_PORT}/`
- Guest customer wizard: `http://localhost:${WEB_PORT}/start-job`
- Tradie landing page: `http://localhost:${WEB_PORT}/for-tradies`
- Guest tradie onboarding wizard: `http://localhost:${WEB_PORT}/join-tradie`
- Preview dashboards:
  - `http://localhost:${WEB_PORT}/preview/customer-dashboard`
  - `http://localhost:${WEB_PORT}/preview/tradie-dashboard`
  - `http://localhost:${WEB_PORT}/preview/business-dashboard`

Notes:
- The guest customer wizard creates/signs in a customer account near the final step, creates/updates the customer profile, and posts a job.
- The guest customer wizard calls the AI Job Planner after the "Need" step to suggest category/urgency/questions. Suggestions are advisory; users can always override category manually.
- The guest customer wizard Photos step supports image upload + optional AI diagnosis hints (issue and trade suggestions). Results remain advisory and category selection stays editable.
- The guest tradie wizard creates/signs in a tradie account near the final step, then creates/updates the tradie profile.
- Hero and wizard inputs include job-type suggestions plus AU suburb/postcode autocomplete (provider-swappable local provider in MVP).
- Use the top navigation `Dark/Light` toggle to preview day/night mode.
- Existing seeded credentials can still be used to test role dashboards directly.

## Admin Feature Flags
Feature flags are admin-controlled at:
- `http://localhost:${WEB_PORT}/admin/feature-flags`

Supported flags include:
- AI Job Planner
- Smart Quote Comparison
- Guest job posting
- Guest tradie onboarding
- Demo dashboards / preview mode
- Theme switcher
- Articles/resources section
- Recommendations/testimonials section
- plus additional future-facing advanced modules

API endpoints:
- `GET /api/v1/feature-flags` (public read for frontend gating)
- `GET /api/v1/admin/feature-flags` (admin)
- `PUT /api/v1/admin/feature-flags/{key}` (admin update)

Behavior:
- Optional capabilities hide/disable cleanly when flags are off.
- Core marketplace flows remain functional when advanced flags are disabled.
- Feature-flag updates are audit logged in `app.admin_actions`.

## AI Job Planner Endpoint
`POST /api/v1/ai/job-planner`

Request:
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/ai/job-planner \
  -H "Content-Type: application/json" \
  -d '{"description":"water leaking from bathroom floor"}'
```

Behavior:
- returns structured advisory suggestions (`category`, `category_id`, `urgency`, `estimated_duration`, `possible_causes`, `suggested_questions`)
- `source` is `llm` when external AI is enabled and succeeds, otherwise `fallback`
- endpoint also requires feature flag `ai_job_planner` to be enabled
- planner failure never blocks job posting; users can proceed with manual category selection

## Job Photo AI Diagnosis Endpoint
`POST /api/v1/jobs/image-diagnosis`

Request (multipart):
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/jobs/image-diagnosis \
  -F "job_id=draft-123" \
  -F "image=@/path/to/leak-photo.jpg"
```

Behavior:
- stores uploaded image to object storage path `uploads/jobs/{job_id}/images/*`
- returns advisory diagnosis payload (`possible_issues`, `recommended_trades`, `confidence`)
- checks feature flag `job_photo_ai_diagnosis` before AI analysis
- when disabled: upload still succeeds and analysis is skipped
- when AI is unavailable: response falls back to manual-guidance message

### Show available Make targets
```bash
make help
```

### Step 19 MVP Readiness Gate
Run the full readiness gate (DB prep, seed, backend tests, frontend lint/build, API smoke checks):
```bash
make readiness
```

What it verifies:
- migrations + demo seed are applied
- backend test suite passes
- frontend lint and production build pass
- API health, auth, discovery, customer/tradie/admin, and AI planner smoke endpoints return success

### Hybrid mode (Postgres in Docker, apps local)
```bash
make db-up
make migrate-up
```

Run backend and frontend in separate terminals:
```bash
make backend
make frontend
```

Stop DB container:
```bash
make db-down
```

### Start everything with Docker
```bash
make docker-up
```

### Stop Docker services
```bash
make docker-down
```

### Start backend only (local)
```bash
make backend
```

### Start frontend only (local)
```bash
make frontend
```

## Docker Usage
`docker-compose.yml` includes:
- `frontend` on `http://localhost:${WEB_PORT}`
- `backend` on `http://localhost:${API_PORT}`
- `postgres` on `localhost:${POSTGRES_PORT}`

The backend service reaches PostgreSQL using host `postgres` inside Docker.

## Backend Health Checks
### Liveness endpoint
```bash
curl http://localhost:${API_PORT}/health
```

### Readiness endpoint (versioned)
```bash
curl http://localhost:${API_PORT}/api/v1/health
```

## Migrations
Migration tooling is wired through `golang-migrate` using SQL files in `backend/migrations`.

Run migrations:
```bash
make migrate-up
```

Rollback migrations:
```bash
make migrate-down
```

## Authentication Endpoints
Base path: `http://localhost:${API_PORT}/api/v1/auth`

### Register
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@example.com","password":"password123","role":"customer"}'
```

### Login
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@example.com","password":"password123"}'
```

### Current User (`/auth/me`)
Use the token returned by register/login:
```bash
curl http://localhost:${API_PORT}/api/v1/auth/me \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

Security hardening note:
- API responses now include baseline security headers.
- JWT-protected and admin-sensitive routes are rate limited by default.

## Categories Endpoints
### Public list
```bash
curl http://localhost:${API_PORT}/api/v1/categories
```

### Public detail
```bash
curl http://localhost:${API_PORT}/api/v1/categories/1
```

### Admin create (authenticated)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/admin/categories \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Tiling","description":"Tile installation and repairs"}'
```

### Admin update (authenticated)
```bash
curl -X PUT http://localhost:${API_PORT}/api/v1/admin/categories/1 \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Plumbing and Drainage","description":"Updated description"}'
```

### Admin delete (authenticated)
```bash
curl -X DELETE http://localhost:${API_PORT}/api/v1/admin/categories/1 \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

## Tradie Onboarding Endpoints
### Create tradie profile (authenticated)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/tradies/profile \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "business_name":"BluePipe Services",
    "description":"Licensed plumbing and maintenance",
    "phone":"0400123456",
    "website":"https://bluepipe.example",
    "category_ids":[1,10],
    "service_areas":[{"city":"Sydney","postcode":"2000"}]
  }'
```

### Update tradie profile (authenticated)
```bash
curl -X PUT http://localhost:${API_PORT}/api/v1/tradies/profile \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "business_name":"BluePipe Services Updated",
    "description":"Updated profile",
    "phone":"0400123456",
    "website":"https://bluepipe.example",
    "category_ids":[1],
    "service_areas":[{"city":"Sydney","postcode":"2000"}]
  }'
```

### Get my tradie profile (authenticated)
```bash
curl http://localhost:${API_PORT}/api/v1/tradies/profile \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Public tradie listing
```bash
curl "http://localhost:${API_PORT}/api/v1/tradies?page=1&limit=12"
```

### Public tradie search and filtering examples
```bash
# Category (slug), verified only, and rating sort
curl "http://localhost:${API_PORT}/api/v1/tradies?category=plumbing&verified=true&sort=rating_desc"

# Location filters
curl "http://localhost:${API_PORT}/api/v1/tradies?suburb=Parramatta"
curl "http://localhost:${API_PORT}/api/v1/tradies?postcode=2150"

# Minimum rating and featured-only filter
curl "http://localhost:${API_PORT}/api/v1/tradies?min_rating=4&featured=true"

# Free-text search over business name/description
curl "http://localhost:${API_PORT}/api/v1/tradies?search=plumbing"
```

### Public tradie detail
```bash
curl http://localhost:${API_PORT}/api/v1/tradies/<TRADIE_PROFILE_UUID>
```

## Customer Profile Endpoints
### Create customer profile (authenticated)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/customers/profile \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name":"Ava",
    "last_name":"Taylor",
    "phone":"0400000111",
    "suburb":"Parramatta",
    "postcode":"2150"
  }'
```

### Update customer profile (authenticated)
```bash
curl -X PUT http://localhost:${API_PORT}/api/v1/customers/profile \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name":"Ava",
    "last_name":"Taylor",
    "phone":"0400000222",
    "suburb":"Parramatta",
    "postcode":"2150"
  }'
```

### Get my customer profile (authenticated)
```bash
curl http://localhost:${API_PORT}/api/v1/customers/profile \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

## Job Posting Endpoints
### Create job (customer authenticated)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/jobs \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "title":"Leaking kitchen tap",
    "description":"Kitchen tap keeps leaking and needs repair.",
    "category_id":1,
    "urgency":"urgent",
    "preferred_time":"Weekday mornings",
    "suburb":"Parramatta",
    "postcode":"2150",
    "budget_min":120,
    "budget_max":300,
    "property_type":"house"
  }'
```

### List my jobs (customer authenticated)
```bash
curl http://localhost:${API_PORT}/api/v1/jobs?page=1&pageSize=20 \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Get my job detail (customer authenticated)
```bash
curl http://localhost:${API_PORT}/api/v1/jobs/<JOB_UUID> \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Update my open job (customer authenticated)
```bash
curl -X PUT http://localhost:${API_PORT}/api/v1/jobs/<JOB_UUID> \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "title":"Leaking kitchen tap - urgent",
    "description":"Updated details",
    "category_id":1,
    "urgency":"within_week",
    "preferred_time":"Any afternoon",
    "suburb":"Parramatta",
    "postcode":"2150",
    "budget_min":150,
    "budget_max":350,
    "property_type":"house",
    "status":"open"
  }'
```

## Matching Endpoints
### Get matches for my job (customer authenticated)
```bash
curl http://localhost:${API_PORT}/api/v1/jobs/<JOB_UUID>/matches \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### List matched jobs for tradie (tradie authenticated)
```bash
curl "http://localhost:${API_PORT}/api/v1/tradie/matches?page=1&pageSize=20" \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Get tradie matched job detail (tradie authenticated)
```bash
curl http://localhost:${API_PORT}/api/v1/tradie/matches/<MATCH_UUID> \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

## Quote Endpoints
### Submit quote from matched lead (tradie authenticated)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/tradie/matches/<MATCH_UUID>/quotes \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 420,
    "message":"Can complete this week with parts included.",
    "estimated_timeline":"2-3 days"
  }'
```

### Get tradie quote for a matched lead (tradie authenticated)
```bash
curl http://localhost:${API_PORT}/api/v1/tradie/matches/<MATCH_UUID>/quotes \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Get quotes for my job (customer authenticated)
```bash
curl http://localhost:${API_PORT}/api/v1/jobs/<JOB_UUID>/quotes \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Get quote detail (customer or tradie authenticated owner)
```bash
curl http://localhost:${API_PORT}/api/v1/quotes/<QUOTE_UUID> \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Accept quote (customer authenticated job owner)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/quotes/<QUOTE_UUID>/accept \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Reject quote (customer authenticated job owner)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/quotes/<QUOTE_UUID>/reject \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

## Step 11 Demo Flow (UI)
1. Register and login as a `customer`.
2. Create customer profile (`/customer/profile`) and create a job (`/customer/jobs/new`).
3. Register and login as a `tradie`.
4. Create tradie profile (`/tradie/profile`) with matching category + service area.
5. Open `/tradie/matches`, open the matched job, and submit a quote.
6. Switch back to the customer account, open `/customer/jobs/<JOB_UUID>`, and compare quotes.
7. Accept or reject a quote from the quote comparison section and verify status updates.

## Review Endpoints
### Submit review for completed engagement (customer authenticated)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/reviews \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "job_id":"<JOB_UUID>",
    "rating":5,
    "title":"Great experience",
    "comment":"Arrived on time and completed the work to a high standard."
  }'
```

### Get my review for a job (customer authenticated)
```bash
curl http://localhost:${API_PORT}/api/v1/jobs/<JOB_UUID>/reviews/me \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Get public tradie reviews
```bash
curl "http://localhost:${API_PORT}/api/v1/tradies/<TRADIE_PROFILE_UUID>/reviews?page=1&pageSize=20"
```

### Get public tradie rating summary
```bash
curl http://localhost:${API_PORT}/api/v1/tradies/<TRADIE_PROFILE_UUID>/rating-summary
```

### Admin list reviews (authenticated admin)
```bash
curl "http://localhost:${API_PORT}/api/v1/admin/reviews?status=published&page=1&pageSize=20" \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Admin hide review (authenticated admin)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/admin/reviews/<REVIEW_UUID>/hide \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Admin publish review (authenticated admin)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/admin/reviews/<REVIEW_UUID>/publish \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

## Step 12 Demo Flow (UI)
1. Complete Step 11 flow so a job has an accepted quote.
2. As customer, set the job status to `completed` on `/customer/jobs/<JOB_UUID>`.
3. Submit a review from the `Review This Engagement` section on the same job detail page.
4. Open `/tradies/<TRADIE_PROFILE_UUID>` and verify the review appears in `Customer Reviews`.
5. Open `/tradies` and verify tradie cards show rating stars and review counts.
6. Login as admin and open `/admin/reviews`.
7. Hide or publish a review, then refresh `/tradies/<TRADIE_PROFILE_UUID>` to confirm moderation visibility updates.

## Admin Governance Endpoints
### Dashboard summary (authenticated admin)
```bash
curl http://localhost:${API_PORT}/api/v1/admin/dashboard/summary \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Users list (authenticated admin)
```bash
curl "http://localhost:${API_PORT}/api/v1/admin/users?page=1&pageSize=20&role=tradie" \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### User detail (authenticated admin)
```bash
curl http://localhost:${API_PORT}/api/v1/admin/users/<USER_ID> \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Tradie moderation list (authenticated admin)
```bash
curl "http://localhost:${API_PORT}/api/v1/admin/tradies?page=1&pageSize=20" \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Verify tradie (authenticated admin)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/admin/tradies/<TRADIE_PROFILE_UUID>/verify \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Reject tradie (authenticated admin)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/admin/tradies/<TRADIE_PROFILE_UUID>/reject \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Feature tradie (authenticated admin)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/admin/tradies/<TRADIE_PROFILE_UUID>/feature \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Unfeature tradie (authenticated admin)
```bash
curl -X POST http://localhost:${API_PORT}/api/v1/admin/tradies/<TRADIE_PROFILE_UUID>/unfeature \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Jobs moderation list (authenticated admin)
```bash
curl "http://localhost:${API_PORT}/api/v1/admin/jobs?page=1&pageSize=20" \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Job moderation detail (authenticated admin)
```bash
curl http://localhost:${API_PORT}/api/v1/admin/jobs/<JOB_UUID> \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

## Step 13 Demo Flow (UI)
1. Login as an `admin` and open `/admin/dashboard` to verify governance summary cards load.
2. Open `/admin/users` and filter by `customer`, `tradie`, and `admin`.
3. Open `/admin/tradies` and verify/reject/feature/unfeature a tradie profile.
4. Open `/admin/jobs` and confirm marketplace job summaries are visible.
5. Open `/admin/reviews` and publish/hide review entries.
6. Open `/admin/categories` and run create/edit/delete actions.
7. Open public `/tradies` and verify featured/verification trust signals update after moderation.
8. (Optional DB check) query `app.admin_actions` to verify audit entries are recorded.

## Frontend Placeholder Routes
- Home: `http://localhost:3000/`
- Categories: `http://localhost:3000/categories`
- Tradies: `http://localhost:3000/tradies`
- Login: `http://localhost:3000/auth/login`
- Register: `http://localhost:3000/auth/register`
- Customer Dashboard: `http://localhost:3000/customer/dashboard`
- Customer Profile: `http://localhost:3000/customer/profile`
- Customer Jobs: `http://localhost:3000/customer/jobs`
- New Customer Job: `http://localhost:3000/customer/jobs/new`
- Customer Job Detail: `http://localhost:3000/customer/jobs/<JOB_UUID>`
- Tradie Dashboard: `http://localhost:3000/tradie/dashboard`
- Tradie Matches: `http://localhost:3000/tradie/matches`
- Tradie Match Detail: `http://localhost:3000/tradie/matches/<MATCH_UUID>`
- Admin Dashboard: `http://localhost:3000/admin/dashboard`
- Admin Users: `http://localhost:3000/admin/users`
- Admin Tradies: `http://localhost:3000/admin/tradies`
- Admin Jobs: `http://localhost:3000/admin/jobs`
- Admin Reviews: `http://localhost:3000/admin/reviews`
- Admin Categories: `http://localhost:3000/admin/categories`
