# Database Design

## Purpose
Define the initial PostgreSQL schema concept for MVP implementation.

## Core Entities
- `users`
- `roles`
- `customer_profiles`
- `tradie_profiles`
- `business_profiles`
- `categories`
- `tradie_categories`
- `service_areas`
- `jobs`
- `job_images`
- `quotes`
- `reviews`
- `featured_listings`
- `verification_status`
- `admin_actions`
- `feature_flags`

## Entity Intent
### users
- Identity record for all account types.
- Stores credentials reference, role association, status, and timestamps.

### roles
- Defines access levels (`customer`, `tradie`, `admin`).

### customer_profiles
- Customer-specific attributes linked one-to-one with `users`.

### tradie_profiles
- Tradie attributes linked one-to-one with `users`.
- Includes verification linkage and reputation summary fields.

### business_profiles
- Business-level metadata, optional relation to owner user/tradie account.

### categories
- Service taxonomy for jobs and provider capabilities.

### tradie_categories
- Many-to-many mapping between tradies/businesses and categories.

### service_areas
- Tradie/business coverage zones (suburb/postcode/city scope).

### jobs
- Customer requests with category, urgency, description, location, and lifecycle status.

### job_images
- Metadata references for media linked to jobs.

### quotes
- Tradie responses to jobs with amount, notes, validity, and status.

### reviews
- Customer feedback for completed jobs with rating and comments.

### featured_listings
- Admin-managed visibility boosts with active date windows.

### verification_status
- Tracks manual verification state and metadata for providers.

### admin_actions
- Audit records for sensitive admin operations.

### feature_flags
- Admin-managed runtime toggles for optional capabilities (AI planner, guest flows, preview mode, advanced UI modules).
- Stores global enabled state plus JSON config payload for future scoped rollout.

## Key Relationships
- `users.role_id -> roles.id` (many users to one role).
- `customer_profiles.user_id -> users.id` (one-to-one).
- `tradie_profiles.user_id -> users.id` (one-to-one).
- `business_profiles.owner_user_id -> users.id` (many businesses to one user, optional).
- `tradie_categories.tradie_profile_id -> tradie_profiles.id`.
- `tradie_categories.category_id -> categories.id`.
- `service_areas.tradie_profile_id -> tradie_profiles.id`.
- `jobs.customer_user_id -> users.id`.
- `jobs.category_id -> categories.id`.
- `job_images.job_id -> jobs.id`.
- `quotes.job_id -> jobs.id`.
- `quotes.tradie_profile_id -> tradie_profiles.id`.
- `reviews.job_id -> jobs.id`.
- `reviews.customer_user_id -> users.id`.
- `reviews.tradie_profile_id -> tradie_profiles.id`.
- `featured_listings.tradie_profile_id -> tradie_profiles.id` (or business target in later extension).
- `verification_status.tradie_profile_id -> tradie_profiles.id`.
- `admin_actions.admin_user_id -> users.id`.
- `feature_flags` is global-scope in MVP (no foreign key dependency yet).

## Data Integrity Rules
- Enforce foreign keys for all relational links.
- Use unique constraints for one-to-one profile tables.
- Enforce one review per completed job per customer.
- Prevent duplicate active quote submissions per tradie per job.
- Keep created/updated timestamps on all mutable entities.

## Schema Evolution Approach
- Use forward-only SQL migrations.
- Keep migration files small and reviewable.
- Separate schema and seed concerns.
- Record non-obvious schema decisions in decision log.
