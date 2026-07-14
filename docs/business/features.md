# Product Features

## AI Maintenance Planner

### Purpose
AI Maintenance Planner helps homeowners proactively maintain their property by generating a 12-month recommended maintenance schedule from property details.

### Customer Benefit
- prevents forgotten maintenance tasks that can become costly repairs
- provides a clear month-by-month maintenance timeline
- improves confidence by linking each task to relevant tradie categories

### Property Data Used
- property type
- bedrooms and bathrooms
- build year (property age)
- location

### Example Schedule
- May: `Gutter cleaning`
- July: `Air conditioner servicing`
- September: `Pest inspection`
- November: `Roof inspection`

### Advisory + Customizable
- maintenance recommendations are advisory, not mandatory
- users can mark tasks complete and regenerate schedules over time

### Feature Control
AI Maintenance Planner is controlled by admin feature flag:
- `ai_maintenance_planner`

When disabled:
- maintenance planner UI is hidden
- no maintenance recommendations are generated

## Tradie Availability Heatmap

### Purpose
Tradie Availability Heatmap estimates marketplace supply by location and category so customers can set realistic response expectations before posting or selecting tradies.

### Customer Benefit
- clearer expectation of likely quote speed in a suburb/postcode
- better scheduling decisions when supply is tight
- improved trust through transparent marketplace signals

### Tradie Benefit
- visibility into demand/supply pressure by area
- clearer opportunity signals for service-area expansion
- better lead planning when a category/location is currently high demand

### Marketplace Benefit
- stronger matching outcomes from expectation alignment
- better conversion from discovery to job posting
- more transparent supply visibility without opaque predictions

### Example output
- Location: `Wollongong NSW 2500`
- Plumbers: `High availability`
- Electricians: `Medium availability`
- Painters: `Low availability`

### Customer Journey
- customer enters suburb/postcode in discovery or job wizard
- system shows category-level availability indicators
- customer sets realistic timing expectations before posting or selecting tradies

### Tradie Insights
- tradies can view demand/supply pressure signals by service area
- low-availability zones indicate potential demand opportunities

### Feature Control
Tradie Availability Heatmap is controlled by admin feature flag:
- `tradie_availability_heatmap`

When disabled:
- availability indicators and heatmap UI are hidden
- normal tradie discovery and job posting flow continues

## Smart Lead Matching

### Purpose
Smart Lead Matching improves how new jobs are routed to tradies by scoring marketplace fit instead of relying on broad, naive routing.

### Customer Benefit
- better first-wave tradie relevance for each job
- higher response likelihood from tradies who are a stronger fit
- faster path from job post to quote activity

### Tradie Benefit
- fewer low-fit leads
- clearer lead priority in tradie dashboard
- transparent explanation for why a lead was routed

### Marketplace Benefit
- better lead quality and response rates
- improved conversion efficiency between job posting and quote submission
- improved trust by keeping routing deterministic and explainable

### Example scoring inputs
- category fit
- service area fit (postcode/suburb)
- tradie rating
- response-speed history
- quote win/acceptance history
- availability signal (lightweight MVP indicator)
- verification status
- featured/premium signal (low-impact and transparent only)

### Explainability requirement
Smart Lead Matching remains deterministic in MVP.  
Each routed lead stores:
- lead score
- score breakdown
- human-readable reasons (for example: `strong category match`, `serves this postcode`, `highly rated`)

### Feature Control
Smart Lead Matching is controlled by admin feature flag:
- `smart_lead_matching`

When disabled:
- system falls back to baseline deterministic matching behavior from earlier steps
- advanced lead score UI is not shown

## Smart Quote Comparison

### Purpose
Smart Quote Comparison helps customers decide faster when multiple tradies quote on the same job.

Instead of reading raw quotes one by one, the system analyzes quotes and highlights clear decision cues.

### Customer Benefit
Customers can compare quotes quickly across:
- price competitiveness
- tradie rating
- response speed
- distance/service-area fit
- reliability signals

This reduces decision friction and makes quote selection more confident.

### Example UX
For one job, the customer sees three quote cards or table rows with badges:

- Quote A: `$420`, `4.9★`, `3 km`, `10 min` -> `Best Value`
- Quote B: `$380`, `4.2★`, `5 km`, `1 hr`
- Quote C: `$520`, `5.0★`, `2 km`, `20 min` -> `Top Rated`

The system also marks one quote as `Recommended` based on deterministic scoring.

### Feature Control
Smart Quote Comparison is controlled by admin feature flag:
- `smart_quote_comparison`

When disabled:
- backend returns standard quote list behavior
- frontend falls back to simple quote list/cards without scoring badges

## Job Photo AI Diagnosis

### Purpose
Job Photo AI Diagnosis helps customers who cannot describe technical issues in text.

Customers can upload a photo during job creation, and the system provides advisory issue hints and recommended tradie categories.

### Customer Benefit
Customers can move faster from "something is broken" to a structured job request by receiving:
- possible problem hints from the image
- suggested tradie categories to choose from
- clearer wording for job details

This improves lead quality and reduces category-selection confusion.

### Example UX
Customer uploads a photo of a leaking area under a sink.

System returns:
- Possible issues:
  - `Pipe leak`
  - `Loose fitting`
  - `Corrosion damage`
- Recommended tradies:
  - `Plumber`
  - `Leak repair specialist`

Customer can still manually choose a different category.

### Feature Control
Job Photo AI Diagnosis is controlled by admin feature flag:
- `job_photo_ai_diagnosis`

When disabled:
- image upload still works
- AI diagnosis is skipped
- customer continues with manual description/category selection
