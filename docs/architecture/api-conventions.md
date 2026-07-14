# API Conventions

## API Style
- RESTful JSON APIs.
- Versioned under `/api/v1`.
- Resource-oriented naming with plural nouns.

## Route Naming
- Use lowercase kebab-case path segments where needed.
- Prefer `/api/v1/resources/{id}` patterns.
- Examples:
- `GET /api/v1/categories`
- `POST /api/v1/jobs`
- `GET /api/v1/jobs/{jobId}/quotes`
- `POST /api/v1/admin/verifications/{id}/approve`

## Request Structure
- `Content-Type: application/json` for JSON endpoints.
- Request body uses explicit field names; avoid overloaded polymorphic payloads.
- Validation errors must include field-level details.

## Response Structure
Success envelope:
```json
{
  "success": true,
  "data": {},
  "meta": {}
}
```

Error envelope:
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request payload",
    "details": [
      { "field": "categoryId", "reason": "required" }
    ]
  },
  "requestId": "req_123"
}
```

## Versioning Rules
- Breaking changes require new API version (`/api/v2`).
- Non-breaking additive fields are allowed in current version.
- Deprecated fields/endpoints must be documented before removal.

## Pagination Rules
- List endpoints support `page` and `pageSize` query params.
- Default `pageSize` defined per endpoint family; must have safe max.
- Response meta should include `page`, `pageSize`, and `total` where feasible.

## Filtering and Sorting
- Filters provided via query parameters.
- Sort format: `sort=field:asc` or `sort=field:desc`.
- Invalid sort/filter values return `400`.

## Authentication Headers
- Use `Authorization: Bearer <token>` for protected endpoints.
- Auth middleware injects actor context for handlers/services.

## Standard Status Code Usage
- `200 OK`: Successful reads/updates.
- `201 Created`: Successful creation.
- `204 No Content`: Successful delete/no body response.
- `400 Bad Request`: Validation or malformed request.
- `401 Unauthorized`: Missing or invalid auth.
- `403 Forbidden`: Authenticated but not permitted.
- `404 Not Found`: Resource absent or inaccessible.
- `409 Conflict`: Invalid state transition or conflicting mutation.
- `422 Unprocessable Entity`: Semantically invalid payload where applicable.
- `500 Internal Server Error`: Unexpected server failure.

## Idempotency Guidance
- `PUT` and `DELETE` operations should be idempotent where possible.
- For critical mutation endpoints, support idempotency keys in later hardening phase if duplicate submission risk becomes significant.

## Observability Requirements
- Include `requestId` in error responses.
- Log endpoint, actor, status code, and duration for each request.
