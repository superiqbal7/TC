# Branching and Commit Strategy

## Branch Model
- `main`: production-ready, protected branch.
- `develop`: integration branch for upcoming release work.
- `feature/*`: short-lived branches for scoped work.
- `hotfix/*`: urgent production fixes branched from `main`.

## Branch Naming
- `feature/<area>-<short-description>`
- `fix/<area>-<short-description>`
- `docs/<area>-<short-description>`
- `chore/<area>-<short-description>`

Examples:
- `feature/backend-job-matching`
- `docs/mvp-requirements-refine`

## Commit Message Convention
Use conventional prefixes with clear intent:
- `feat:` new user-facing capability
- `fix:` bug fix
- `docs:` documentation only
- `chore:` maintenance/tooling
- `refactor:` internal code change without behavior change
- `test:` test additions/changes

Examples:
- `feat: add customer job request draft endpoint`
- `fix: enforce quote expiry validation`
- `docs: define API error envelope standard`

## Pull Request Expectations
- PRs should stay focused on one logical change.
- Include summary, scope, testing notes, and impacted docs.
- Link to relevant requirement/decision when applicable.
- Update changelog and decision log when required by workflow.
- At least one reviewer approval before merge to `develop` or `main`.

## Merge Policy
- Prefer squash merge for clean history in feature branches.
- Keep `main` releasable at all times.
- Rebase feature branches on latest `develop` before merge when conflicts are likely.
