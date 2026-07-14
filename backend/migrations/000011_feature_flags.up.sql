-- Feature flag foundation.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS app.feature_flags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    scope TEXT NOT NULL DEFAULT 'global',
    config_json JSONB NOT NULL DEFAULT '{}'::JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT feature_flags_scope_check CHECK (scope IN ('global'))
);

CREATE INDEX IF NOT EXISTS feature_flags_key_idx ON app.feature_flags (key);
CREATE INDEX IF NOT EXISTS feature_flags_enabled_idx ON app.feature_flags (is_enabled);

INSERT INTO app.feature_flags (key, name, description, is_enabled, scope, config_json)
VALUES
    ('ai_job_planner', 'AI Job Planner', 'Natural-language planning suggestions for customer job wizard.', TRUE, 'global', '{}'::JSONB),
    ('instant_price_estimator', 'Instant Price Estimator', 'Show AI-assisted instant price ranges before quotes.', FALSE, 'global', '{}'::JSONB),
    ('tradie_availability_heatmap', 'Tradie Availability Heatmap', 'Show supply-density and availability heatmap in discovery.', FALSE, 'global', '{}'::JSONB),
    ('smart_quote_comparison', 'Smart Quote Comparison', 'Enhanced quote comparison table and ranking indicators.', TRUE, 'global', '{}'::JSONB),
    ('job_photo_ai_diagnosis', 'Job Photo AI Diagnosis', 'Photo-based issue hints in customer job flow.', FALSE, 'global', '{}'::JSONB),
    ('smart_lead_matching', 'Smart Lead Matching', 'Advanced lead matching enhancements beyond baseline deterministic rules.', FALSE, 'global', '{}'::JSONB),
    ('materials_marketplace', 'Materials Marketplace', 'Marketplace module for materials and supplier listings.', FALSE, 'global', '{}'::JSONB),
    ('tradie_scheduling', 'Tradie Scheduling', 'Calendar and scheduling workflows for tradies.', FALSE, 'global', '{}'::JSONB),
    ('maintenance_plans', 'Maintenance Plans', 'Structured recurring maintenance plan offerings.', FALSE, 'global', '{}'::JSONB),
    ('home_maintenance_subscription', 'Home Maintenance Subscription', 'Customer subscription plans for recurring services.', FALSE, 'global', '{}'::JSONB),
    ('guest_job_posting', 'Guest Job Posting', 'Allow anonymous users to start and complete guided customer job posting.', TRUE, 'global', '{}'::JSONB),
    ('guest_tradie_onboarding', 'Guest Tradie Onboarding', 'Allow anonymous tradies/businesses to start guided onboarding.', TRUE, 'global', '{}'::JSONB),
    ('demo_dashboards', 'Demo Dashboards', 'Expose public preview/demo dashboards before login.', TRUE, 'global', '{}'::JSONB),
    ('theme_switcher', 'Theme Switcher', 'Enable public theme switcher (light/dark/system).', TRUE, 'global', '{}'::JSONB),
    ('articles_resources_section', 'Articles/Resources Section', 'Show homepage resources and cost guide cards.', TRUE, 'global', '{}'::JSONB),
    ('recommendations_testimonials_section', 'Recommendations/Testimonials Section', 'Show homepage recommendation and testimonial cards.', TRUE, 'global', '{}'::JSONB)
ON CONFLICT (key) DO NOTHING;
