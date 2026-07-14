# MVP Scope

## Scope Statement
The TradieConnect MVP must prove both marketplace viability and conversion viability.

Required proof points:
1. Customers and tradies can complete the core marketplace loop.
2. Guest-first onboarding flows can convert visitors into active users.

Core marketplace loop:
1. Customer posts structured job.
2. Rules-based matching identifies relevant tradies.
3. Tradies submit quotes.
4. Customer selects tradie.
5. Customer leaves review after completion.

Core conversion loop:
1. Visitor lands on conversion-focused page.
2. Visitor starts guided customer/tradie flow as guest.
3. Visitor completes flow with low friction.
4. Account is created/linked during or at completion.

## Included Features by Role
### Public Users
- Conversion-focused homepage with strong customer/tradie CTAs.
- Dedicated tradie/business landing page.
- Browse categories and tradie listings.
- View tradie profile summaries and trust signals.
- Access demo/preview dashboards using sample data.

### Customers
- Start job wizard as guest from homepage.
- Complete guided multi-step job posting flow.
- Provide contact details near final step.
- Auto-create/link account on submission.
- Log in later to manage own jobs and quotes.
- Compare quotes, select tradie, and submit review.

### Tradies / Service Businesses
- Start onboarding as guest from tradie landing page.
- Complete guided onboarding steps (service areas, categories, business details).
- Auto-create/link account during onboarding.
- Access tradie dashboard after onboarding.
- Receive matched leads after verification and submit quotes.

### Admins
- Manage users and governance operations.
- Verify/reject tradies/businesses.
- Moderate jobs and reviews.
- Manage categories and featured listings.
- Toggle optional and advanced capabilities through feature flags.
- Access audit logs.

## Launch Strategy Constraints (Mandatory for MVP)
- Launch in one city only.
- Launch with limited categories (initially plumbing and electrical).
- Use manual provider verification.
- Use deterministic matching rules (no AI dependency).

## UX Baseline Constraints (Mandatory for MVP)
- Dark blue + white primary visual language.
- Mobile-friendly layouts for all core flows.
- Guided multi-step forms for customer/tradie onboarding.
- Prominent CTA hierarchy on landing pages.
- Clear loading, empty, and error states for key journeys.

## Explicit MVP Exclusions
- AI-led diagnosis and automated recommendations.
- Native mobile apps.
- Real-time chat/messaging.
- Escrow/payment orchestration.
- Advanced marketing automation suites.

## MVP Success Metrics
### Conversion Metrics
- Visitor -> start customer wizard rate.
- Visitor -> start tradie onboarding rate.
- Customer wizard completion rate.
- Tradie onboarding completion rate.
- Guest submission -> account-linked activation rate.

### Marketplace Activation Metrics
- Percentage of customers who submit at least one job.
- Percentage of verified tradies who submit at least one quote.
- Percentage of posted jobs receiving at least one quote.

### Marketplace Quality Metrics
- Average qualified quotes per open job.
- Lead acceptance-to-hire conversion rate.
- Percentage of completed jobs with reviews.

### Operational Stability Metrics
- Verification turnaround time.
- Admin moderation backlog size.
