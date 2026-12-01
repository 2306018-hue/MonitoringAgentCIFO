-- Rollback Migration 010
ALTER TABLE notification_settings
    DROP COLUMN IF EXISTS quiet_hours_end,
    DROP COLUMN IF EXISTS quiet_hours_start,
    DROP COLUMN IF EXISTS quiet_hours_enabled,
    DROP COLUMN IF EXISTS auto_resolve_alert,
    DROP COLUMN IF EXISTS info_alert,
    DROP COLUMN IF EXISTS warning_alert,
    DROP COLUMN IF EXISTS critical_alert;

ALTER TABLE system_settings
    DROP COLUMN IF EXISTS ai_analysis_threshold,
    DROP COLUMN IF EXISTS ai_auto_remediation,
    DROP COLUMN IF EXISTS refresh_interval,
    DROP COLUMN IF EXISTS retention_days;
