# Core User Journeys

## Purpose
This document defines the end-to-end journeys the MVP must support, with a focus on guest-first conversion and guided completion.

## Journey 1: Public Visitor Journey (Conversion First)
### Goal
A visitor immediately understands the platform and is pushed into one of two high-intent paths:
- Post a job
- Join as a tradie/business

### Steps
1. Visitor lands on conversion-focused homepage.
2. Visitor sees clear customer CTA and tradie CTA above the fold.
3. Visitor sees trust signals, how-it-works, featured categories, and featured tradies.
4. Visitor enters either customer wizard or tradie onboarding flow.
5. If visitor is not ready, visitor can still browse listings and preview role dashboards.

### Backend/State Expectations
- Public data endpoints remain available without authentication.
- Flow start endpoints must support guest context/session.
- Anonymous preview endpoints must never expose private user data.

## Journey 2: Guest-First Customer Journey
### Goal
A customer can start posting immediately and only provide account/contact details near completion.

### Steps
1. Customer opens homepage and clicks primary customer CTA.
2. Customer starts guided multi-step job wizard with job-type and location suggestions.
3. Wizard collects structured need details (category, urgency, property, description, budget).
4. Wizard includes a photo-upload placeholder step (notes now, file upload later).
5. Near final step, customer provides contact details (email and/or phone).
5. System posts the job and creates or links account automatically.
6. Customer lands on confirmation page with next steps.
7. Customer can log in later to manage job, quotes, and review.

### Backend/State Expectations
- Guest wizard supports staged draft state until submission.
- Job submission requires final contact checkpoint.
- Account link/creation must be deterministic and idempotent.
- Submitted guest jobs must become visible in customer job management after login.

## Journey 3: Authenticated Customer Journey
### Goal
Authenticated customers can manage ongoing jobs and quotes with minimal friction.

### Steps
1. Customer logs in (email/phone method per current auth capability).
2. Customer sees dashboard with job status and quote highlights.
3. Customer compares quotes and accepts/rejects.
4. Customer marks completion and leaves review.

### Backend/State Expectations
- Strict ownership checks on jobs/quotes/reviews.
- Clear state transitions for open/assigned/completed jobs.
- Review eligibility tied to completed engagement only.

## Journey 4: Guest-First Tradie/Business Journey
### Goal
Tradies/businesses can begin onboarding from a dedicated landing page without login-first friction.

### Steps
1. Visitor lands on "For Tradies" page.
2. Visitor enters business location and service area using location suggestions.
3. Visitor views demand/value proof (sample leads, benefits, trust mechanisms).
4. Visitor completes guided onboarding steps (business basics, contact details, service scope).
5. Account is created or linked during flow.
6. User lands in tradie dashboard or onboarding-completion state.

### Backend/State Expectations
- Tradie onboarding supports guest initiation with staged data capture.
- Account identity binding occurs at defined checkpoint.
- Verification status begins as pending until admin action.

## Journey 5: Demo / Preview Journey (Non-Logged-In)
### Goal
Non-auth visitors can understand customer, tradie, and business value quickly.

### Steps
1. Visitor opens preview sections from homepage or role pages.
2. Visitor sees sample dashboard cards and representative workflow states.
3. Visitor is offered CTA to start real journey.

### Backend/State Expectations
- Preview data must use synthetic/sample datasets.
- No tenant-specific or user-sensitive data in preview mode.
- Preview API responses should be stable and fast.

## Journey 6: Admin Journey
### Goal
Admins maintain trust, quality, and marketplace health.

### Steps
1. Admin logs in and opens governance dashboard.
2. Admin verifies/rejects tradies.
3. Admin moderates reviews and flagged entities.
4. Admin manages categories and featured listings.
5. Admin monitors conversion and onboarding quality signals.

### Backend/State Expectations
- All admin operations require strict role enforcement.
- Governance actions must be audit logged.
- Conversion/onboarding reporting should use aggregated safe metrics.

## Journey State Model (MVP)
- Job states: `open`, `cancelled`, `completed`
- Quote states: `submitted`, `accepted`, `rejected`, `withdrawn`
- Verification states: `pending`, `verified`, `rejected`
- Guest flow states: `started`, `draft`, `submitted`, `account_linked`

## Implementation Notes
- Keep flows deterministic and easy to explain.
- Prefer shorter, guided forms over long unstructured forms.
- Ensure every major flow has clear CTA, loading, empty, and error states.
