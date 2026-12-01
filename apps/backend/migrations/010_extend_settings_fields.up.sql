-- Migration 010: Persist frontend system and notification settings fields
ALTER TABLE system_settings
    ADD COLUMN IF NOT EXISTS retention_days INTEGER NOT NULL DEFAULT 30,
    ADD COLUMN IF NOT EXISTS refresh_interval INTEGER NOT NULL DEFAULT 10,
    ADD COLUMN IF NOT EXISTS ai_auto_remediation BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS ai_analysis_threshold DOUBLE PRECISION NOT NULL DEFAULT 0.85;

ALTER TABLE notification_settings
    ADD COLUMN IF NOT EXISTS critical_alert BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS warning_alert BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS info_alert BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS auto_resolve_alert BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS quiet_hours_enabled BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS quiet_hours_start VARCHAR(10) NOT NULL DEFAULT '22:00',
    ADD COLUMN IF NOT EXISTS quiet_hours_end VARCHAR(10) NOT NULL DEFAULT '07:00';
