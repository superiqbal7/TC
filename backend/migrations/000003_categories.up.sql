-- Step 06 categories foundation.

CREATE TABLE IF NOT EXISTS app.categories (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

INSERT INTO app.categories (name, slug, description)
VALUES
    ('Plumbing', 'plumbing', 'Pipes, leaks, drains, and water system repairs.'),
    ('Electrical', 'electrical', 'Wiring, lighting, safety checks, and electrical repairs.'),
    ('Carpentry', 'carpentry', 'Woodwork, framing, cabinetry, and structural timber work.'),
    ('Painting', 'painting', 'Interior and exterior painting for homes and small businesses.'),
    ('Cleaning', 'cleaning', 'General, deep, and end-of-lease cleaning services.'),
    ('Gardening', 'gardening', 'Garden maintenance, lawn care, pruning, and landscaping basics.'),
    ('Roof Repair', 'roof-repair', 'Roof leak repair, tile replacement, and roof maintenance.'),
    ('Pest Control', 'pest-control', 'Inspection and treatment for common household pests.'),
    ('Appliance Repair', 'appliance-repair', 'Diagnosis and repair for home appliances.'),
    ('Handyman', 'handyman', 'General home fixes and small repair tasks.')
ON CONFLICT (slug) DO NOTHING;
