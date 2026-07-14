# AI Features

## Feature: AI Job Planner

## Why this exists
Customers often struggle to describe issues in technical service terms.
The AI Job Planner converts plain-language descriptions into a structured draft, so the guided wizard becomes easier to complete.

## User Value
- faster category selection from natural language
- clearer urgency and duration framing
- better question prompts for complete job details
- reduced confusion in early job posting steps

## Core Behavior
Input:
- free-text problem description (for example: "water leaking from bathroom floor")

Output:
- suggested category (+ mapped internal category ID when available)
- subcategory hints
- urgency suggestion
- estimated duration
- likely causes
- suggested follow-up questions

## Product Rules
- AI output is advisory only.
- Users can always change category and details before submission.
- Final posted job data is user-confirmed, not AI-forced.
- Planner failure does not block job posting.
- Admin can enable/disable the planner globally via feature flags.

## Failure Handling
If AI provider call fails or is disabled:
- fall back to deterministic keyword-based planning
- keep flow fully functional
- continue to manual selection as needed

## UX Placement
Planner is integrated into guest-first customer wizard (`/start-job`):
1. customer enters what they need help with
2. planner generates structured suggestions
3. category step shows suggestions and remains editable
4. customer completes wizard and submits job

## MVP Guardrails
- no autonomous decisions that bypass user review
- no hidden AI actions changing final job data after confirmation
- no dependency on AI for critical path availability

## Future Extensions (Post-MVP)
- richer troubleshooting question trees by category
- confidence scoring displayed to users
- multilingual plain-language parsing
- historical feedback loop from accepted quotes and completed jobs
