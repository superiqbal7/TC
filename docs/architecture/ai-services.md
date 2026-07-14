# AI Services Architecture

## Purpose
TradieConnect uses an AI Job Planner to convert free-text customer problems into a structured advisory job plan before final job submission.

This service improves onboarding clarity without removing user control.

## Scope in MVP
Current AI scope includes:
- free-text job description analysis
- category suggestion mapped to existing category IDs
- urgency estimation (`low`, `medium`, `high`)
- estimated duration suggestion
- possible cause suggestions
- suggested follow-up questions for the wizard
- admin-controlled enable/disable via feature flags (`ai_job_planner`)

Out of scope for this phase:
- automatic job posting without user review
- autonomous category locking
- quote or tradie ranking by AI

## Backend Components

### Module Location
- `backend/internal/ai/ai_client.go`
- `backend/internal/ai/job_planner.go`
- `backend/internal/ai/handler.go`

### Key Responsibilities
- `OpenAIClient`:
  - calls an OpenAI-compatible Chat Completions API in JSON mode
  - returns normalized model output
- `JobPlannerService`:
  - validates request input
  - loads marketplace categories from PostgreSQL
  - calls AI client when enabled
  - maps model category text to existing category IDs
  - applies deterministic fallback when AI is unavailable or ambiguous
  - returns advisory plan output
- `Handler`:
  - exposes `POST /api/v1/ai/job-planner`
  - returns standardized API envelope responses

## Request/Response Contract

### Endpoint
`POST /api/v1/ai/job-planner`

### Request
```json
{
  "description": "water leaking from bathroom floor"
}
```

### Response (example)
```json
{
  "success": true,
  "message": "job plan generated",
  "data": {
    "category": "Plumbing",
    "category_id": 1,
    "subcategories": ["leak repair", "pipe inspection"],
    "urgency": "high",
    "estimated_duration": "1-3 hours",
    "possible_causes": ["broken pipe", "grout damage", "waterproofing failure"],
    "suggested_questions": [
      "Where is the leak coming from?",
      "Is the leak constant or occasional?",
      "Do you see visible pipe damage?"
    ],
    "advisory_only": true,
    "source": "llm"
  }
}
```

## Fallback Strategy
If external AI is disabled, unavailable, or returns unusable output:
- planner switches to deterministic fallback logic
- category is inferred from keyword mapping
- urgency/questions/causes are generated from rule-based templates
- response still succeeds with `source: "fallback"`

This ensures the user flow never blocks on AI dependency.

## Configuration
Environment variables:
- `AI_JOB_PLANNER_ENABLED`
- `AI_API_BASE_URL`
- `AI_MODEL`
- `AI_API_KEY`
- `AI_TIMEOUT`

Defaults keep AI external calls disabled unless explicitly configured.

## Integration with Job Flow
Frontend `start-job` wizard calls planner after the first "Need" step:
1. customer enters free-text need
2. planner returns structured suggestions
3. category is preselected when mapping exists
4. customer can edit category manually
5. final job creation uses customer-confirmed values

This preserves user control while reducing early friction.

## Feature Flag Governance
- AI planner availability is controlled by `feature_flags` table key: `ai_job_planner`.
- If disabled, API returns a safe feature-disabled response and frontend falls back to manual category selection.
- This keeps AI advisory and optional while core job posting remains available.
