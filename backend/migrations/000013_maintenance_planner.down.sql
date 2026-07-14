-- Roll back Step 23 AI maintenance planner foundation.

DELETE FROM app.feature_flags
WHERE key = 'ai_maintenance_planner';

DROP TABLE IF EXISTS app.maintenance_tasks;
DROP TABLE IF EXISTS app.property_profiles;
