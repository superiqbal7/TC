# UX Conversion Strategy

## Purpose
Define the UX and conversion strategy that guides TradieConnect MVP design and implementation.

## Product Experience Principles
- Conversion-first above-the-fold design.
- Guided flows over open-ended forms.
- Trust visible early (verification, reviews, social proof placeholders).
- Low cognitive load for first-time and low-digital-literacy users.
- Mobile-first readability and interaction sizing.
- Consistent dark blue and white visual identity.

## Homepage Strategy
Homepage must operate as a conversion page, not only an informational page.

Required sections:
- Hero with clear customer and tradie CTAs
- Quick-start service need input with suggestion/autocomplete behavior
- AU suburb/postcode entry with selectable location suggestions
- How it works (simple 3-step or 4-step explanation)
- Popular jobs cards for common services
- Featured categories
- Featured tradies
- Trust/social proof section
- Resource/cost-guide section
- Strong footer with role navigation and support links

## Guest-First Customer Conversion Model
Primary conversion model:
1. Start job from homepage as guest.
2. Complete multi-step wizard.
3. Capture contact details near end.
4. Submit job and auto-link account.
5. Prompt login to continue job management.

Design implications:
- Avoid early hard auth gates.
- Keep step progress visible.
- Keep each step small with clear field validation.

## Guest-First Tradie/Business Conversion Model
Primary supply-side model:
1. Start from "For Tradies" page.
2. Capture basic scope and area.
3. Show demand/value proof.
4. Complete guided onboarding.
5. Create/link account and continue to dashboard.

Design implications:
- Benefits and expected outcomes should appear before full form completion.
- Progress states must communicate effort remaining.

## Preview / Demo Mode Strategy
Non-logged-in users should be able to preview customer and tradie value.

Preview scope:
- Sample dashboard cards
- Sample jobs/leads/quotes widgets
- Sample ratings/performance snapshots

Rules:
- Use static or synthetic data only.
- Never expose private or tenant data.
- Include CTA to start real flow.

## UX Quality Baseline for MVP
- Every major page has loading, empty, and error states.
- Primary CTA is visually dominant and clear.
- Forms have inline validation and clear next action.
- Navigation labels reflect user intent, not internal terminology.
- Critical flows are fully usable on mobile.
- Light/dark theme support must preserve contrast and readability.

## Conversion Metrics to Track
- Homepage -> start job wizard rate
- Homepage -> start tradie onboarding rate
- Job wizard completion rate
- Tradie onboarding completion rate
- Guest -> account-linked completion rate
- Preview -> real flow CTA conversion rate

## Engineering Notes
- Frontend route architecture should separate marketing, onboarding, preview, and authenticated dashboards.
- Backend should support guest session flow and post-submit account linkage.
- Instrument core conversion events at each step boundary.
