package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/cifo-monitoring/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SettingsRepository interface
type SettingsRepository interface {
	GetSystemSettings(ctx context.Context) (*model.SystemSettings, error)
	UpdateSystemSettings(ctx context.Context, s *model.SystemSettings) (*model.SystemSettings, error)
	GetNotificationSettings(ctx context.Context) (*model.NotificationSettings, error)
	UpdateNotificationSettings(ctx context.Context, n *model.NotificationSettings) (*model.NotificationSettings, error)
}

// PostgresSettingsRepository pgxpool implementation
type PostgresSettingsRepository struct {
	pool *pgxpool.Pool
}

// NewSettingsRepository constructor
func NewSettingsRepository(pool *pgxpool.Pool) *PostgresSettingsRepository {
	return &PostgresSettingsRepository{pool: pool}
}

// GetSystemSettings retrieves system settings
func (r *PostgresSettingsRepository) GetSystemSettings(ctx context.Context) (*model.SystemSettings, error) {
	query := `
		SELECT id, app_name, default_theme, language, timezone,
		       retention_days, refresh_interval, ai_auto_remediation, ai_analysis_threshold,
		       ai_default_model, ai_default_provider, ai_monthly_budget_usd, ai_max_tokens_per_request,
		       ai_model_preference_order, session_timeout_minutes, max_login_attempts,
		       require_mfa, maintenance_mode, created_at, updated_at
		FROM system_settings
		ORDER BY created_at ASC
		LIMIT 1`

	var s model.SystemSettings
	err := r.pool.QueryRow(ctx, query).Scan(
		&s.ID, &s.AppName, &s.DefaultTheme, &s.Language, &s.Timezone,
		&s.RetentionDays, &s.RefreshInterval, &s.AIAutoRemediation, &s.AIAnalysisThreshold,
		&s.AIDefaultModel, &s.AIDefaultProvider, &s.AIMonthlyBudgetUSD, &s.AIMaxTokensPerRequest,
		&s.AIModelPreferenceOrder, &s.SessionTimeoutMinutes, &s.MaxLoginAttempts,
		&s.RequireMFA, &s.MaintenanceMode, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// default fallback
			return &model.SystemSettings{
				AppName:                "CIFO Platform",
				DefaultTheme:           "dark",
				Language:               "id",
				Timezone:               "Asia/Jakarta",
				RetentionDays:          30,
				RefreshInterval:        10,
				AIAutoRemediation:      false,
				AIAnalysisThreshold:    0.85,
				AIDefaultModel:         "gemini-2.0-flash",
				AIDefaultProvider:      "google",
				AIMonthlyBudgetUSD:     50.00,
				AIMaxTokensPerRequest:  4096,
				AIModelPreferenceOrder: []string{"google", "openai", "anthropic", "ollama", "mock"},
				SessionTimeoutMinutes:  60,
				MaxLoginAttempts:       5,
			}, nil
		}
		return nil, fmt.Errorf("get system settings: %w", err)
	}

	return &s, nil
}

// UpdateSystemSettings updates system settings (inserting first row if table is empty).
func (r *PostgresSettingsRepository) UpdateSystemSettings(ctx context.Context, s *model.SystemSettings) (*model.SystemSettings, error) {
	if s.ID == "" {
		insertQuery := `
			INSERT INTO system_settings (
				app_name, default_theme, language, timezone,
				retention_days, refresh_interval, ai_auto_remediation, ai_analysis_threshold,
				ai_default_model, ai_default_provider, ai_monthly_budget_usd, ai_max_tokens_per_request,
				ai_model_preference_order, session_timeout_minutes, max_login_attempts,
				require_mfa, maintenance_mode
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
			RETURNING id, app_name, default_theme, language, timezone,
			          retention_days, refresh_interval, ai_auto_remediation, ai_analysis_threshold,
			          ai_default_model, ai_default_provider, ai_monthly_budget_usd, ai_max_tokens_per_request,
			          ai_model_preference_order, session_timeout_minutes, max_login_attempts,
			          require_mfa, maintenance_mode, created_at, updated_at`
		var inserted model.SystemSettings
		err := r.pool.QueryRow(ctx, insertQuery,
			s.AppName, s.DefaultTheme, s.Language, s.Timezone,
			s.RetentionDays, s.RefreshInterval, s.AIAutoRemediation, s.AIAnalysisThreshold,
			s.AIDefaultModel, s.AIDefaultProvider, s.AIMonthlyBudgetUSD, s.AIMaxTokensPerRequest,
			s.AIModelPreferenceOrder, s.SessionTimeoutMinutes, s.MaxLoginAttempts,
			s.RequireMFA, s.MaintenanceMode,
		).Scan(
			&inserted.ID, &inserted.AppName, &inserted.DefaultTheme, &inserted.Language, &inserted.Timezone,
			&inserted.RetentionDays, &inserted.RefreshInterval, &inserted.AIAutoRemediation, &inserted.AIAnalysisThreshold,
			&inserted.AIDefaultModel, &inserted.AIDefaultProvider, &inserted.AIMonthlyBudgetUSD, &inserted.AIMaxTokensPerRequest,
			&inserted.AIModelPreferenceOrder, &inserted.SessionTimeoutMinutes, &inserted.MaxLoginAttempts,
			&inserted.RequireMFA, &inserted.MaintenanceMode, &inserted.CreatedAt, &inserted.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("insert system settings: %w", err)
		}
		return &inserted, nil
	}

	query := `
		UPDATE system_settings
		SET app_name = $1, default_theme = $2, language = $3, timezone = $4,
		    retention_days = $5, refresh_interval = $6, ai_auto_remediation = $7, ai_analysis_threshold = $8,
		    ai_default_model = $9, ai_default_provider = $10, ai_monthly_budget_usd = $11,
		    ai_max_tokens_per_request = $12, ai_model_preference_order = $13,
		    session_timeout_minutes = $14, max_login_attempts = $15,
		    require_mfa = $16, maintenance_mode = $17, updated_at = NOW()
		WHERE id = $18
		RETURNING id, app_name, default_theme, language, timezone,
		          retention_days, refresh_interval, ai_auto_remediation, ai_analysis_threshold,
		          ai_default_model, ai_default_provider, ai_monthly_budget_usd, ai_max_tokens_per_request,
		          ai_model_preference_order, session_timeout_minutes, max_login_attempts,
		          require_mfa, maintenance_mode, created_at, updated_at`

	var updated model.SystemSettings
	err := r.pool.QueryRow(ctx, query,
		s.AppName, s.DefaultTheme, s.Language, s.Timezone,
		s.RetentionDays, s.RefreshInterval, s.AIAutoRemediation, s.AIAnalysisThreshold,
		s.AIDefaultModel, s.AIDefaultProvider, s.AIMonthlyBudgetUSD,
		s.AIMaxTokensPerRequest, s.AIModelPreferenceOrder,
		s.SessionTimeoutMinutes, s.MaxLoginAttempts,
		s.RequireMFA, s.MaintenanceMode, s.ID,
	).Scan(
		&updated.ID, &updated.AppName, &updated.DefaultTheme, &updated.Language, &updated.Timezone,
		&updated.RetentionDays, &updated.RefreshInterval, &updated.AIAutoRemediation, &updated.AIAnalysisThreshold,
		&updated.AIDefaultModel, &updated.AIDefaultProvider, &updated.AIMonthlyBudgetUSD, &updated.AIMaxTokensPerRequest,
		&updated.AIModelPreferenceOrder, &updated.SessionTimeoutMinutes, &updated.MaxLoginAttempts,
		&updated.RequireMFA, &updated.MaintenanceMode, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update system settings: %w", err)
	}

	return &updated, nil
}

// GetNotificationSettings retrieves notification settings
func (r *PostgresSettingsRepository) GetNotificationSettings(ctx context.Context) (*model.NotificationSettings, error) {
	query := `
		SELECT id, COALESCE(telegram_bot_token_ref, ''), COALESCE(telegram_chat_id, ''),
		       telegram_enabled, inapp_enabled, alert_batching_window_seconds,
		       critical_alert, warning_alert, info_alert, auto_resolve_alert,
		       quiet_hours_enabled, quiet_hours_start, quiet_hours_end,
		       created_at, updated_at
		FROM notification_settings
		ORDER BY created_at ASC
		LIMIT 1`

	var n model.NotificationSettings
	err := r.pool.QueryRow(ctx, query).Scan(
		&n.ID, &n.TelegramBotTokenRef, &n.TelegramChatID,
		&n.TelegramEnabled, &n.InAppEnabled, &n.AlertBatchingWindowSeconds,
		&n.CriticalAlert, &n.WarningAlert, &n.InfoAlert, &n.AutoResolveAlert,
		&n.QuietHoursEnabled, &n.QuietHoursStart, &n.QuietHoursEnd,
		&n.CreatedAt, &n.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &model.NotificationSettings{
				TelegramBotTokenRef:        "",
				TelegramChatID:             "",
				TelegramEnabled:            false,
				InAppEnabled:               true,
				AlertBatchingWindowSeconds: 120,
				CriticalAlert:              true,
				WarningAlert:               true,
				InfoAlert:                  false,
				AutoResolveAlert:           true,
				QuietHoursEnabled:          false,
				QuietHoursStart:            "22:00",
				QuietHoursEnd:              "07:00",
			}, nil
		}
		return nil, fmt.Errorf("get notification settings: %w", err)
	}

	return &n, nil
}

// UpdateNotificationSettings updates notification settings (inserting first row if empty).
func (r *PostgresSettingsRepository) UpdateNotificationSettings(ctx context.Context, n *model.NotificationSettings) (*model.NotificationSettings, error) {
	if n.ID == "" {
		insertQuery := `
			INSERT INTO notification_settings (
				telegram_bot_token_ref, telegram_chat_id, telegram_enabled, inapp_enabled, alert_batching_window_seconds,
				critical_alert, warning_alert, info_alert, auto_resolve_alert,
				quiet_hours_enabled, quiet_hours_start, quiet_hours_end
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			RETURNING id, COALESCE(telegram_bot_token_ref, ''), COALESCE(telegram_chat_id, ''),
			          telegram_enabled, inapp_enabled, alert_batching_window_seconds,
			          critical_alert, warning_alert, info_alert, auto_resolve_alert,
			          quiet_hours_enabled, quiet_hours_start, quiet_hours_end,
			          created_at, updated_at`
		var inserted model.NotificationSettings
		err := r.pool.QueryRow(ctx, insertQuery,
			n.TelegramBotTokenRef, n.TelegramChatID, n.TelegramEnabled, n.InAppEnabled, n.AlertBatchingWindowSeconds,
			n.CriticalAlert, n.WarningAlert, n.InfoAlert, n.AutoResolveAlert,
			n.QuietHoursEnabled, n.QuietHoursStart, n.QuietHoursEnd,
		).Scan(
			&inserted.ID, &inserted.TelegramBotTokenRef, &inserted.TelegramChatID,
			&inserted.TelegramEnabled, &inserted.InAppEnabled, &inserted.AlertBatchingWindowSeconds,
			&inserted.CriticalAlert, &inserted.WarningAlert, &inserted.InfoAlert, &inserted.AutoResolveAlert,
			&inserted.QuietHoursEnabled, &inserted.QuietHoursStart, &inserted.QuietHoursEnd,
			&inserted.CreatedAt, &inserted.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("insert notification settings: %w", err)
		}
		return &inserted, nil
	}

	query := `
		UPDATE notification_settings
		SET telegram_bot_token_ref = $1, telegram_chat_id = $2,
		    telegram_enabled = $3, inapp_enabled = $4,
		    alert_batching_window_seconds = $5,
		    critical_alert = $6, warning_alert = $7, info_alert = $8, auto_resolve_alert = $9,
		    quiet_hours_enabled = $10, quiet_hours_start = $11, quiet_hours_end = $12,
		    updated_at = NOW()
		WHERE id = $13
		RETURNING id, COALESCE(telegram_bot_token_ref, ''), COALESCE(telegram_chat_id, ''),
		          telegram_enabled, inapp_enabled, alert_batching_window_seconds,
		          critical_alert, warning_alert, info_alert, auto_resolve_alert,
		          quiet_hours_enabled, quiet_hours_start, quiet_hours_end,
		          created_at, updated_at`

	var updated model.NotificationSettings
	err := r.pool.QueryRow(ctx, query,
		n.TelegramBotTokenRef, n.TelegramChatID,
		n.TelegramEnabled, n.InAppEnabled,
		n.AlertBatchingWindowSeconds,
		n.CriticalAlert, n.WarningAlert, n.InfoAlert, n.AutoResolveAlert,
		n.QuietHoursEnabled, n.QuietHoursStart, n.QuietHoursEnd,
		n.ID,
	).Scan(
		&updated.ID, &updated.TelegramBotTokenRef, &updated.TelegramChatID,
		&updated.TelegramEnabled, &updated.InAppEnabled, &updated.AlertBatchingWindowSeconds,
		&updated.CriticalAlert, &updated.WarningAlert, &updated.InfoAlert, &updated.AutoResolveAlert,
		&updated.QuietHoursEnabled, &updated.QuietHoursStart, &updated.QuietHoursEnd,
		&updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update notification settings: %w", err)
	}

	return &updated, nil
}
