#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

API_PORT="${API_PORT:-8080}"
API_BASE_URL="http://localhost:${API_PORT}"
DEMO_ADMIN_EMAIL="${DEMO_ADMIN_EMAIL:-admin@tradieconnect.local}"
DEMO_ADMIN_PASSWORD="${DEMO_ADMIN_PASSWORD:-Admin@12345}"
DEMO_CUSTOMER_EMAIL="${DEMO_CUSTOMER_EMAIL:-customer@tradieconnect.local}"
DEMO_CUSTOMER_PASSWORD="${DEMO_CUSTOMER_PASSWORD:-Customer@12345}"
DEMO_TRADIE_EMAIL="${DEMO_TRADIE_EMAIL:-tradie@tradieconnect.local}"
DEMO_TRADIE_PASSWORD="${DEMO_TRADIE_PASSWORD:-Tradie@12345}"

BACKEND_PID=""
BACKEND_LOG="tmp/readiness-backend.log"

cleanup() {
  if [[ -n "${BACKEND_PID}" ]] && kill -0 "${BACKEND_PID}" 2>/dev/null; then
    kill "${BACKEND_PID}" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

log() {
  printf '[readiness] %s\n' "$1"
}

json_eval() {
  local expression="$1"
  node -e '
const fs=require("fs");
const expression=process.argv[1];
const input=fs.readFileSync(0,"utf8");
const obj=JSON.parse(input);
let value;
try {
  value=Function("obj","return ("+expression+")")(obj);
} catch (error) {
  process.exit(2);
}
if (value === undefined || value === null) {
  process.exit(3);
}
if (typeof value === "object") {
  process.stdout.write(JSON.stringify(value));
} else {
  process.stdout.write(String(value));
}
' "$expression"
}

api_get() {
  local path="$1"
  local token="${2:-}"
  if [[ -n "$token" ]]; then
    curl -fsS "${API_BASE_URL}${path}" -H "Authorization: Bearer ${token}"
  else
    curl -fsS "${API_BASE_URL}${path}"
  fi
}

api_post() {
  local path="$1"
  local body="$2"
  local token="${3:-}"
  if [[ -n "$token" ]]; then
    curl -fsS -X POST "${API_BASE_URL}${path}" \
      -H "Authorization: Bearer ${token}" \
      -H "Content-Type: application/json" \
      -d "${body}"
  else
    curl -fsS -X POST "${API_BASE_URL}${path}" \
      -H "Content-Type: application/json" \
      -d "${body}"
  fi
}

assert_success_response() {
  local response="$1"
  local endpoint="$2"
  local success
  success="$(printf '%s' "$response" | json_eval 'obj.success')"
  if [[ "$success" != "true" ]]; then
    printf '[readiness] endpoint failed: %s\n%s\n' "$endpoint" "$response" >&2
    exit 1
  fi
}

get_token() {
  local email="$1"
  local password="$2"
  local login_response
  login_response="$(api_post "/api/v1/auth/login" "{\"email\":\"${email}\",\"password\":\"${password}\"}")"
  assert_success_response "$login_response" "/api/v1/auth/login"
  printf '%s' "$login_response" | json_eval 'obj.data.token'
}

ensure_backend_running() {
  if curl -fsS "${API_BASE_URL}/health" >/dev/null 2>&1; then
    log "backend already running on ${API_BASE_URL}"
    return
  fi

  log "starting backend for API smoke checks"
  mkdir -p tmp
  (
    cd backend
    go run ./cmd/server > "../${BACKEND_LOG}" 2>&1
  ) &
  BACKEND_PID=$!

  local attempts=0
  until curl -fsS "${API_BASE_URL}/health" >/dev/null 2>&1; do
    attempts=$((attempts + 1))
    if [[ $attempts -gt 40 ]]; then
      log "backend failed to start; see ${BACKEND_LOG}"
      exit 1
    fi
    sleep 0.5
  done

  log "backend started for smoke checks"
}

run_static_checks() {
  log "running backend tests"
  (cd backend && go test ./...)

  log "running frontend lint"
  (cd frontend && npm run lint)

  log "running frontend production build"
  (cd frontend && npm run build)
}

run_api_smoke_checks() {
  log "running API smoke checks"
  ensure_backend_running

  local live_response
  live_response="$(api_get "/health")"
  assert_success_response "$live_response" "/health"

  local ready_response
  ready_response="$(api_get "/api/v1/health")"
  assert_success_response "$ready_response" "/api/v1/health"

  local admin_token customer_token tradie_token
  admin_token="$(get_token "$DEMO_ADMIN_EMAIL" "$DEMO_ADMIN_PASSWORD")"
  customer_token="$(get_token "$DEMO_CUSTOMER_EMAIL" "$DEMO_CUSTOMER_PASSWORD")"
  tradie_token="$(get_token "$DEMO_TRADIE_EMAIL" "$DEMO_TRADIE_PASSWORD")"

  local categories_response tradies_response jobs_response tradie_matches_response
  local admin_summary_response reviews_response planner_response

  categories_response="$(api_get "/api/v1/categories?page=1&pageSize=5")"
  assert_success_response "$categories_response" "/api/v1/categories"

  tradies_response="$(api_get "/api/v1/tradies?page=1&limit=5")"
  assert_success_response "$tradies_response" "/api/v1/tradies"

  jobs_response="$(api_get "/api/v1/jobs?page=1&pageSize=5" "$customer_token")"
  assert_success_response "$jobs_response" "/api/v1/jobs"

  local first_job_id
  first_job_id="$(printf '%s' "$jobs_response" | json_eval 'obj.data.items[0].id')"

  local job_matches_response job_quotes_response
  job_matches_response="$(api_get "/api/v1/jobs/${first_job_id}/matches" "$customer_token")"
  assert_success_response "$job_matches_response" "/api/v1/jobs/{id}/matches"

  job_quotes_response="$(api_get "/api/v1/jobs/${first_job_id}/quotes" "$customer_token")"
  assert_success_response "$job_quotes_response" "/api/v1/jobs/{id}/quotes"

  tradie_matches_response="$(api_get "/api/v1/tradie/matches?page=1&pageSize=5" "$tradie_token")"
  assert_success_response "$tradie_matches_response" "/api/v1/tradie/matches"

  admin_summary_response="$(api_get "/api/v1/admin/dashboard/summary" "$admin_token")"
  assert_success_response "$admin_summary_response" "/api/v1/admin/dashboard/summary"

  reviews_response="$(api_get "/api/v1/admin/reviews?page=1&pageSize=5" "$admin_token")"
  assert_success_response "$reviews_response" "/api/v1/admin/reviews"

  planner_response="$(api_post "/api/v1/ai/job-planner" '{"description":"water leaking from bathroom floor"}')"
  assert_success_response "$planner_response" "/api/v1/ai/job-planner"

  local tradie_count job_count review_count planner_source
  tradie_count="$(printf '%s' "$tradies_response" | json_eval 'obj.data.total')"
  job_count="$(printf '%s' "$jobs_response" | json_eval 'obj.data.total')"
  review_count="$(printf '%s' "$reviews_response" | json_eval 'obj.data.total')"
  planner_source="$(printf '%s' "$planner_response" | json_eval 'obj.data.source')"

  log "smoke summary: tradies=${tradie_count}, customer_jobs=${job_count}, admin_reviews=${review_count}, planner_source=${planner_source}"
}

main() {
  log "preparing demo database state"
  make db-up >/dev/null
  make demo-ready >/dev/null

  run_static_checks
  run_api_smoke_checks

  log "MVP readiness checks passed"
}

main "$@"
