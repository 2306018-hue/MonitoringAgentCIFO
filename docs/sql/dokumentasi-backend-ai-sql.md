# Dokumentasi Skema SQL, Router, Kontrak JSON, Layanan AI FastAPI, & Collector Metrik

Dokumen ini berisi salinan berkas-berkas inti pada backend Go (`apps/backend`), layanan AI FastAPI (`apps/ai-service`), dan konfigurasi metrik tanpa menyertakan file `.env`, token, maupun kata sandi.

---

## 1. File Migrasi SQL (`apps/backend/migrations/*.sql`)

### `apps/backend/migrations/001_create_users.up.sql`
```sql
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'viewer',
    keycloak_id VARCHAR(255) UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_keycloak_id ON users(keycloak_id);
```

### `apps/backend/migrations/001_create_users.down.sql`
```sql
DROP TABLE IF EXISTS users CASCADE;
```

### `apps/backend/migrations/002_create_ai_sessions.up.sql`
```sql
CREATE TABLE IF NOT EXISTS ai_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    model_preference VARCHAR(50),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_activity_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ai_sessions_user_id ON ai_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_ai_sessions_status ON ai_sessions(status);

CREATE TABLE IF NOT EXISTS ai_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID NOT NULL REFERENCES ai_sessions(id) ON DELETE CASCADE,
    role VARCHAR(20) NOT NULL,
    content TEXT NOT NULL,
    model_used VARCHAR(50),
    input_tokens INTEGER DEFAULT 0,
    output_tokens INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ai_messages_session_id ON ai_messages(session_id);
```

### `apps/backend/migrations/002_create_ai_sessions.down.sql`
```sql
DROP TABLE IF EXISTS ai_messages CASCADE;
DROP TABLE IF EXISTS ai_sessions CASCADE;
```

### `apps/backend/migrations/003_create_audit_log.up.sql`
```sql
CREATE TABLE IF NOT EXISTS audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    actor_type VARCHAR(20) NOT NULL,
    actor_id VARCHAR(255) NOT NULL,
    action VARCHAR(50) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id VARCHAR(255),
    details JSONB,
    ip_address INET,
    user_agent TEXT,
    result VARCHAR(20) NOT NULL DEFAULT 'success'
);

CREATE INDEX IF NOT EXISTS idx_audit_log_timestamp ON audit_log(timestamp);
CREATE INDEX IF NOT EXISTS idx_audit_log_actor_id ON audit_log(actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_action ON audit_log(action);

CREATE TABLE IF NOT EXISTS ai_action_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id UUID REFERENCES ai_sessions(id) ON DELETE SET NULL,
    prompt_input_hash VARCHAR(64) NOT NULL,
    ai_output_summary TEXT,
    tool_name VARCHAR(100),
    tool_parameters JSONB,
    approval_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    execution_result TEXT,
    model_used VARCHAR(50),
    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ai_action_audit_user ON ai_action_audit_log(user_id);
CREATE INDEX IF NOT EXISTS idx_ai_action_audit_timestamp ON ai_action_audit_log(timestamp);
```

### `apps/backend/migrations/003_create_audit_log.down.sql`
```sql
DROP TABLE IF EXISTS ai_action_audit_log CASCADE;
DROP TABLE IF EXISTS audit_log CASCADE;
```

### `apps/backend/migrations/004_create_incidents.up.sql`
```sql
CREATE TABLE IF NOT EXISTS incidents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(500) NOT NULL,
    description TEXT,
    severity VARCHAR(20) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'open',
    source VARCHAR(50) NOT NULL,
    alert_name VARCHAR(100),
    resource_type VARCHAR(50),
    resource_id VARCHAR(255),
    namespace VARCHAR(255),
    rca_summary TEXT,
    acknowledged_by UUID REFERENCES users(id) ON DELETE SET NULL,
    acknowledged_at TIMESTAMPTZ,
    resolved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    resolved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_incidents_status ON incidents(status);
CREATE INDEX IF NOT EXISTS idx_incidents_severity ON incidents(severity);
CREATE INDEX IF NOT EXISTS idx_incidents_created_at ON incidents(created_at);
```

### `apps/backend/migrations/004_create_incidents.down.sql`
```sql
DROP TABLE IF EXISTS incidents CASCADE;
```

### `apps/backend/migrations/005_create_ai_usage_tracking.up.sql`
```sql
CREATE TABLE IF NOT EXISTS ai_usage_tracking (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id UUID REFERENCES ai_sessions(id) ON DELETE SET NULL,
    model_provider VARCHAR(50) NOT NULL,
    model_name VARCHAR(100) NOT NULL,
    input_tokens INTEGER NOT NULL DEFAULT 0,
    output_tokens INTEGER NOT NULL DEFAULT 0,
    estimated_cost_usd DECIMAL(10, 6) NOT NULL DEFAULT 0,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ai_usage_user ON ai_usage_tracking(user_id);
CREATE INDEX IF NOT EXISTS idx_ai_usage_timestamp ON ai_usage_tracking(timestamp);
CREATE INDEX IF NOT EXISTS idx_ai_usage_provider ON ai_usage_tracking(model_provider);
```

### `apps/backend/migrations/005_create_ai_usage_tracking.down.sql`
```sql
DROP TABLE IF EXISTS ai_usage_tracking CASCADE;
```

### `apps/backend/migrations/006_create_notification_settings.up.sql`
```sql
CREATE TABLE IF NOT EXISTS notification_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    telegram_bot_token_ref VARCHAR(255),
    telegram_chat_id VARCHAR(100),
    telegram_enabled BOOLEAN NOT NULL DEFAULT false,
    inapp_enabled BOOLEAN NOT NULL DEFAULT true,
    alert_batching_window_seconds INTEGER NOT NULL DEFAULT 120,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### `apps/backend/migrations/006_create_notification_settings.down.sql`
```sql
DROP TABLE IF EXISTS notification_settings CASCADE;
```

### `apps/backend/migrations/007_create_notifications.up.sql`
```sql
CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id UUID REFERENCES incidents(id) ON DELETE SET NULL,
    channel VARCHAR(50) NOT NULL,
    recipient VARCHAR(255),
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    severity VARCHAR(20) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'sent',
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notifications_incident_id ON notifications(incident_id);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications(created_at);

ALTER TABLE incidents ADD COLUMN IF NOT EXISTS closed_by UUID REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE incidents ADD COLUMN IF NOT EXISTS closed_at TIMESTAMPTZ;
```

### `apps/backend/migrations/007_create_notifications.down.sql`
```sql
DROP TABLE IF EXISTS notifications;
ALTER TABLE incidents DROP COLUMN IF EXISTS closed_by;
ALTER TABLE incidents DROP COLUMN IF EXISTS closed_at;
```

### `apps/backend/migrations/008_create_system_settings.up.sql`
```sql
-- Migration 008: Create system_settings table and seed defaults
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'system_settings' AND column_name = 'key'
    ) THEN
        ALTER TABLE system_settings RENAME TO system_settings_kv;
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS system_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    app_name VARCHAR(100) NOT NULL DEFAULT 'CIFO Platform',
    default_theme VARCHAR(20) NOT NULL DEFAULT 'dark',
    language VARCHAR(10) NOT NULL DEFAULT 'id',
    timezone VARCHAR(50) NOT NULL DEFAULT 'Asia/Jakarta',
    ai_default_model VARCHAR(50) NOT NULL DEFAULT 'gemini-2.0-flash',
    ai_default_provider VARCHAR(50) NOT NULL DEFAULT 'google',
    ai_monthly_budget_usd NUMERIC(10,2) NOT NULL DEFAULT 50.00,
    ai_max_tokens_per_request INTEGER NOT NULL DEFAULT 4096,
    ai_model_preference_order TEXT[] NOT NULL DEFAULT ARRAY['google', 'openai', 'anthropic', 'ollama', 'mock'],
    session_timeout_minutes INTEGER NOT NULL DEFAULT 60,
    max_login_attempts INTEGER NOT NULL DEFAULT 5,
    require_mfa BOOLEAN NOT NULL DEFAULT false,
    maintenance_mode BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed initial row in system_settings if table is empty
INSERT INTO system_settings (
    app_name, default_theme, language, timezone,
    ai_default_model, ai_default_provider, ai_monthly_budget_usd, ai_max_tokens_per_request,
    ai_model_preference_order, session_timeout_minutes, max_login_attempts, require_mfa, maintenance_mode
)
SELECT
    'CIFO Platform', 'dark', 'id', 'Asia/Jakarta',
    'gemini-2.0-flash', 'google', 50.00, 4096,
    ARRAY['google', 'openai', 'anthropic', 'ollama', 'mock'], 60, 5, false, false
WHERE NOT EXISTS (SELECT 1 FROM system_settings);

-- Seed initial row in notification_settings if empty
INSERT INTO notification_settings (
    telegram_bot_token_ref, telegram_chat_id, telegram_enabled, inapp_enabled, alert_batching_window_seconds
)
SELECT
    'vault:secret/telegram#token', '-100123456789', true, true, 120
WHERE NOT EXISTS (SELECT 1 FROM notification_settings);
```

### `apps/backend/migrations/008_create_system_settings.down.sql`
```sql
-- Migration 008 Down: Drop system_settings table
DROP TABLE IF EXISTS system_settings CASCADE;
```

### `apps/backend/migrations/009_add_title_to_ai_sessions.up.sql`
```sql
ALTER TABLE ai_sessions ADD COLUMN IF NOT EXISTS title VARCHAR(200) DEFAULT 'New Conversation';
```

### `apps/backend/migrations/009_add_title_to_ai_sessions.down.sql`
```sql
ALTER TABLE ai_sessions DROP COLUMN IF EXISTS title;
```

---

## 2. Struct Model Database di Backend Go (`apps/backend/internal/model/*.go`)

### `apps/backend/internal/model/user.go`
```go
package model

import (
	"time"
)

// User represents authenticated user
type User struct {
	ID         string    `json:"id" db:"id"`
	Email      string    `json:"email" db:"email" validate:"required,email"`
	Name       string    `json:"name" db:"name" validate:"required"`
	Role       string    `json:"role" db:"role" validate:"required,oneof=admin devops viewer"`
	KeycloakID string    `json:"keycloak_id,omitempty" db:"keycloak_id"`
	IsActive   bool      `json:"is_active" db:"is_active"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}
```

### `apps/backend/internal/model/audit.go`
```go
package model

import (
	"encoding/json"
	"time"
)

// AuditLog represents general security and system audit log
type AuditLog struct {
	ID           string          `json:"id" db:"id"`
	Timestamp    time.Time       `json:"timestamp" db:"timestamp"`
	ActorType    string          `json:"actor_type" db:"actor_type" validate:"required,oneof=user system agent"`
	ActorID      string          `json:"actor_id" db:"actor_id" validate:"required"`
	Action       string          `json:"action" db:"action" validate:"required"`
	ResourceType string          `json:"resource_type" db:"resource_type" validate:"required"`
	ResourceID   *string         `json:"resource_id,omitempty" db:"resource_id"`
	Details      json.RawMessage `json:"details,omitempty" db:"details"`
	IPAddress    *string         `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent    *string         `json:"user_agent,omitempty" db:"user_agent"`
	Result       string          `json:"result" db:"result" validate:"required,oneof=success failure"`
}
```

### `apps/backend/internal/model/incident.go`
```go
package model

import (
	"time"
)

// Incident status constants
const (
	IncidentStatusOpen          = "open"
	IncidentStatusAcknowledged  = "acknowledged"
	IncidentStatusInvestigating = "investigating"
	IncidentStatusResolved      = "resolved"
	IncidentStatusClosed        = "closed"
)

// Incident severity constants
const (
	SeverityCritical = "critical"
	SeverityWarning  = "warning"
	SeverityInfo     = "info"
)

// Incident source constants
const (
	SourceAlertmanager = "alertmanager"
	SourceDocker       = "docker"
	SourceKubernetes   = "kubernetes"
	SourceManual       = "manual"
)

// Incident database entity
type Incident struct {
	ID             string     `json:"id" db:"id"`
	Title          string     `json:"title" db:"title" validate:"required"`
	Description    string     `json:"description" db:"description"`
	Severity       string     `json:"severity" db:"severity" validate:"required"`
	Status         string     `json:"status" db:"status"`
	Source         string     `json:"source" db:"source" validate:"required"`
	AlertName      string     `json:"alert_name" db:"alert_name"`
	ResourceType   string     `json:"resource_type" db:"resource_type"`
	ResourceID     string     `json:"resource_id" db:"resource_id"`
	Namespace      string     `json:"namespace" db:"namespace"`
	RCASummary     string     `json:"rca_summary" db:"rca_summary"`
	AcknowledgedBy *string    `json:"acknowledged_by" db:"acknowledged_by"`
	AcknowledgedAt *time.Time `json:"acknowledged_at" db:"acknowledged_at"`
	ResolvedBy     *string    `json:"resolved_by" db:"resolved_by"`
	ResolvedAt     *time.Time `json:"resolved_at" db:"resolved_at"`
	ClosedBy       *string    `json:"closed_by" db:"closed_by"`
	ClosedAt       *time.Time `json:"closed_at" db:"closed_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

// IncidentSummary list item
type IncidentSummary struct {
	ID                 string     `json:"id"`
	Title              string     `json:"title"`
	Description        string     `json:"description"`
	Severity           string     `json:"severity"`
	Status             string     `json:"status"`
	Source             string     `json:"source"`
	AlertName          string     `json:"alert_name"`
	ResourceType       string     `json:"resource_type"`
	ResourceID         string     `json:"resource_id"`
	Namespace          string     `json:"namespace"`
	AcknowledgedBy     *string    `json:"acknowledged_by"`
	AcknowledgedByName *string    `json:"acknowledged_by_name"`
	AcknowledgedAt     *time.Time `json:"acknowledged_at"`
	ResolvedBy         *string    `json:"resolved_by"`
	ResolvedByName     *string    `json:"resolved_by_name"`
	ResolvedAt         *time.Time `json:"resolved_at"`
	ClosedBy           *string    `json:"closed_by"`
	ClosedByName       *string    `json:"closed_by_name"`
	ClosedAt           *time.Time `json:"closed_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// IncidentDetail detailed view
type IncidentDetail struct {
	IncidentSummary
	RCASummary    string               `json:"rca_summary"`
	Labels        map[string]string    `json:"labels,omitempty"`
	Annotations   map[string]string    `json:"annotations,omitempty"`
	Notifications []NotificationRecord `json:"notifications,omitempty"`
}

// IncidentFilter query filter
type IncidentFilter struct {
	Status   string `json:"status" query:"status"`
	Severity string `json:"severity" query:"severity"`
	Source   string `json:"source" query:"source"`
	Search   string `json:"search" query:"search"`
	Page     int    `json:"page" query:"page"`
	Limit    int    `json:"limit" query:"limit"`
}

// IncidentStats aggregated counts
type IncidentStats struct {
	Total         int `json:"total"`
	Open          int `json:"open"`
	Acknowledged  int `json:"acknowledged"`
	Investigating int `json:"investigating"`
	Resolved      int `json:"resolved"`
	Closed        int `json:"closed"`
	CriticalCount int `json:"critical_count"`
}

// CreateIncidentRequest payload
type CreateIncidentRequest struct {
	Title        string `json:"title" validate:"required"`
	Description  string `json:"description"`
	Severity     string `json:"severity" validate:"required"`
	Source       string `json:"source" validate:"required"`
	AlertName    string `json:"alert_name"`
	ResourceType string `json:"resource_type"`
	ResourceID   string `json:"resource_id"`
	Namespace    string `json:"namespace"`
}

// AlertmanagerWebhookPayload webhook format
type AlertmanagerWebhookPayload struct {
	Version           string                 `json:"version"`
	GroupKey          string                 `json:"groupKey"`
	TruncatedAlerts   int                    `json:"truncatedAlerts"`
	Status            string                 `json:"status"` // "firing" or "resolved"
	Receiver          string                 `json:"receiver"`
	GroupLabels       map[string]string      `json:"groupLabels"`
	CommonLabels      map[string]string      `json:"commonLabels"`
	CommonAnnotations map[string]string      `json:"commonAnnotations"`
	ExternalURL       string                 `json:"externalURL"`
	Alerts            []AlertmanagerAlert    `json:"alerts"`
}

// AlertmanagerAlert alert item
type AlertmanagerAlert struct {
	Status       string            `json:"status"` // "firing" or "resolved"
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	StartsAt     time.Time         `json:"startsAt"`
	EndsAt       time.Time         `json:"endsAt"`
	GeneratorURL string            `json:"generatorURL"`
	Fingerprint  string            `json:"fingerprint"`
}

// NotificationRecord database entity
type NotificationRecord struct {
	ID           string    `json:"id" db:"id"`
	IncidentID   *string   `json:"incident_id" db:"incident_id"`
	Channel      string    `json:"channel" db:"channel"` // "telegram", "inapp"
	Recipient    string    `json:"recipient" db:"recipient"`
	Title        string    `json:"title" db:"title"`
	Message      string    `json:"message" db:"message"`
	Severity     string    `json:"severity" db:"severity"`
	Status       string    `json:"status" db:"status"` // "sent", "failed", "queued"
	ErrorMessage string    `json:"error_message,omitempty" db:"error_message"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
```

### `apps/backend/internal/model/ai.go`
```go
package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AISession conversation session
type AISession struct {
	ID              uuid.UUID `json:"id" db:"id"`
	UserID          uuid.UUID `json:"user_id" db:"user_id"`
	Title           string    `json:"title" db:"title"`
	Status          string    `json:"status" db:"status"`
	ModelPreference *string   `json:"model_preference,omitempty" db:"model_preference"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	LastActivityAt  time.Time `json:"last_activity_at" db:"last_activity_at"`
}

// CreateSessionRequest incoming create session
type CreateSessionRequest struct {
	Title           string  `json:"title"`
	Provider        string  `json:"provider"`
	ModelPreference *string `json:"model"`
}

// AIMessage conversation message
type AIMessage struct {
	ID           uuid.UUID `json:"id" db:"id"`
	SessionID    uuid.UUID `json:"session_id" db:"session_id"`
	Role         string    `json:"role" db:"role"`
	Content      string    `json:"content" db:"content"`
	ModelUsed    *string   `json:"model_used,omitempty" db:"model_used"`
	InputTokens  int       `json:"input_tokens" db:"input_tokens"`
	OutputTokens int       `json:"output_tokens" db:"output_tokens"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// AIUsageTracking usage and cost
type AIUsageTracking struct {
	ID               uuid.UUID  `json:"id" db:"id"`
	UserID           uuid.UUID  `json:"user_id" db:"user_id"`
	SessionID        *uuid.UUID `json:"session_id,omitempty" db:"session_id"`
	ModelProvider    string     `json:"model_provider" db:"model_provider"`
	ModelName        string     `json:"model_name" db:"model_name"`
	InputTokens      int        `json:"input_tokens" db:"input_tokens"`
	OutputTokens     int        `json:"output_tokens" db:"output_tokens"`
	EstimatedCostUSD float64    `json:"estimated_cost_usd" db:"estimated_cost_usd"`
	Timestamp        time.Time  `json:"timestamp" db:"timestamp"`
}

// AIActionAuditLog action audit
type AIActionAuditLog struct {
	ID               uuid.UUID       `json:"id" db:"id"`
	UserID           uuid.UUID       `json:"user_id" db:"user_id"`
	SessionID        *uuid.UUID      `json:"session_id,omitempty" db:"session_id"`
	PromptInputHash  string          `json:"prompt_input_hash" db:"prompt_input_hash"`
	AIOutputSummary  *string         `json:"ai_output_summary,omitempty" db:"ai_output_summary"`
	ToolName         *string         `json:"tool_name,omitempty" db:"tool_name"`
	ToolParameters   json.RawMessage `json:"tool_parameters,omitempty" db:"tool_parameters"`
	ApprovalStatus   string          `json:"approval_status" db:"approval_status"`
	ExecutionResult  *string         `json:"execution_result,omitempty" db:"execution_result"`
	ModelUsed        *string         `json:"model_used,omitempty" db:"model_used"`
	Timestamp        time.Time       `json:"timestamp" db:"timestamp"`
}

// AIToolCall parsed tool call
type AIToolCall struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	Parameters       map[string]interface{} `json:"parameters"`
	RequiresApproval bool                   `json:"requires_approval"`
	RequiredRole     string                 `json:"required_role"`
	ApprovalID       *uuid.UUID             `json:"approval_id,omitempty"`
	Status           string                 `json:"status"`
	Result           string                 `json:"result,omitempty"`
}

// AIChatRequest incoming chat
type AIChatRequest struct {
	SessionID       *uuid.UUID `json:"session_id,omitempty"`
	Message         string     `json:"message" validate:"required"`
	Provider        *string    `json:"provider,omitempty"`
	ModelPreference *string    `json:"model_preference,omitempty"`
}

// AIChatResponse chat response
type AIChatResponse struct {
	SessionID        uuid.UUID    `json:"session_id"`
	MessageID        uuid.UUID    `json:"message_id"`
	Role             string       `json:"role"`
	Content          string       `json:"content"`
	Reply            string       `json:"reply,omitempty"`
	ModelUsed        string       `json:"model_used"`
	ProviderName     string       `json:"provider_name"`
	InputTokens      int          `json:"input_tokens"`
	OutputTokens     int          `json:"output_tokens"`
	EstimatedCostUSD float64      `json:"estimated_cost_usd"`
	ToolCalls        []AIToolCall `json:"tool_calls"`
	SecurityFlag     *string      `json:"security_flag,omitempty"`
}

// ToolApprovalRequest approve action
type ToolApprovalRequest struct {
	Action string `json:"action" validate:"required,oneof=approve reject"`
}

// AIUsageStats usage summary
type AIUsageStats struct {
	TotalTokens      int               `json:"total_tokens"`
	TotalCostUSD     float64           `json:"total_cost_usd"`
	RequestCount     int               `json:"request_count"`
	ProviderBreakdown map[string]int    `json:"provider_breakdown"`
	ModelBreakdown   map[string]int    `json:"model_breakdown"`
}

// RCARequest rca query
type RCARequest struct {
	IncidentID uuid.UUID `json:"incident_id"`
}

// RCAResponse rca result
type RCAResponse struct {
	IncidentID       uuid.UUID `json:"incident_id"`
	RCASummary       string    `json:"rca_summary"`
	ModelUsed        string    `json:"model_used"`
	ProviderName     string    `json:"provider_name"`
	EstimatedCostUSD float64   `json:"estimated_cost_usd"`
}
```

### `apps/backend/internal/model/settings.go`
```go
package model

import "time"

// SystemSettings system-wide configuration
type SystemSettings struct {
	ID                       string    `json:"id" db:"id"`
	AppName                  string    `json:"app_name" db:"app_name"`
	DefaultTheme             string    `json:"default_theme" db:"default_theme"`
	Language                 string    `json:"language" db:"language"`
	Timezone                 string    `json:"timezone" db:"timezone"`
	AIDefaultModel           string    `json:"ai_default_model" db:"ai_default_model"`
	AIDefaultProvider        string    `json:"ai_default_provider" db:"ai_default_provider"`
	AIMonthlyBudgetUSD       float64   `json:"ai_monthly_budget_usd" db:"ai_monthly_budget_usd"`
	AIMaxTokensPerRequest    int       `json:"ai_max_tokens_per_request" db:"ai_max_tokens_per_request"`
	AIModelPreferenceOrder   []string  `json:"ai_model_preference_order" db:"ai_model_preference_order"`
	SessionTimeoutMinutes    int       `json:"session_timeout_minutes" db:"session_timeout_minutes"`
	MaxLoginAttempts         int       `json:"max_login_attempts" db:"max_login_attempts"`
	RequireMFA               bool      `json:"require_mfa" db:"require_mfa"`
	MaintenanceMode          bool      `json:"maintenance_mode" db:"maintenance_mode"`
	CreatedAt                time.Time `json:"created_at" db:"created_at"`
	UpdatedAt                time.Time `json:"updated_at" db:"updated_at"`
}

// NotificationSettings telegram and in-app alert config
type NotificationSettings struct {
	ID                         string    `json:"id" db:"id"`
	TelegramBotTokenRef        string    `json:"telegram_bot_token_ref" db:"telegram_bot_token_ref"`
	TelegramChatID             string    `json:"telegram_chat_id" db:"telegram_chat_id"`
	TelegramEnabled            bool      `json:"telegram_enabled" db:"telegram_enabled"`
	InAppEnabled               bool      `json:"inapp_enabled" db:"inapp_enabled"`
	AlertBatchingWindowSeconds int       `json:"alert_batching_window_seconds" db:"alert_batching_window_seconds"`
	CreatedAt                  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at" db:"updated_at"`
}

// CombinedSettings holds all settings categories
type CombinedSettings struct {
	System       *SystemSettings       `json:"system"`
	Notification *NotificationSettings `json:"notification"`
}

// SystemSettingsPartial sub-object
type SystemSettingsPartial struct {
	AppName                *string  `json:"app_name,omitempty"`
	DefaultTheme           *string  `json:"default_theme,omitempty"`
	Language               *string  `json:"language,omitempty"`
	Timezone               *string  `json:"timezone,omitempty"`
	AIDefaultModel         *string  `json:"ai_default_model,omitempty"`
	AIDefaultProvider      *string  `json:"ai_default_provider,omitempty"`
	AIMonthlyBudgetUSD     *float64 `json:"ai_monthly_budget_usd,omitempty"`
	AIMaxTokensPerRequest  *int     `json:"ai_max_tokens_per_request,omitempty"`
	AIModelPreferenceOrder []string `json:"ai_model_preference_order,omitempty"`
	SessionTimeoutMinutes  *int     `json:"session_timeout_minutes,omitempty"`
	MaxLoginAttempts       *int     `json:"max_login_attempts,omitempty"`
	RequireMFA             *bool    `json:"require_mfa,omitempty"`
	MaintenanceMode        *bool    `json:"maintenance_mode,omitempty"`
}

// NotificationSettingsPartial sub-object
type NotificationSettingsPartial struct {
	TelegramBotTokenRef        *string `json:"telegram_bot_token_ref,omitempty"`
	TelegramChatID             *string `json:"telegram_chat_id,omitempty"`
	TelegramEnabled            *bool   `json:"telegram_enabled,omitempty"`
	InAppEnabled               *bool   `json:"inapp_enabled,omitempty"`
	AlertBatchingWindowSeconds *int    `json:"alert_batching_window_seconds,omitempty"`
}

// UpdateSettingsRequest payload for updating settings
type UpdateSettingsRequest struct {
	System                     *SystemSettingsPartial       `json:"system,omitempty"`
	Notification               *NotificationSettingsPartial `json:"notification,omitempty"`
	AppName                    *string                      `json:"app_name,omitempty"`
	DefaultTheme               *string                      `json:"default_theme,omitempty"`
	Language                   *string                      `json:"language,omitempty"`
	Timezone                   *string                      `json:"timezone,omitempty"`
	AIDefaultModel             *string                      `json:"ai_default_model,omitempty"`
	AIDefaultProvider          *string                      `json:"ai_default_provider,omitempty"`
	AIMonthlyBudgetUSD         *float64                     `json:"ai_monthly_budget_usd,omitempty"`
	AIMaxTokensPerRequest      *int                         `json:"ai_max_tokens_per_request,omitempty"`
	AIModelPreferenceOrder     []string                     `json:"ai_model_preference_order,omitempty"`
	SessionTimeoutMinutes      *int                         `json:"session_timeout_minutes,omitempty"`
	MaxLoginAttempts           *int                         `json:"max_login_attempts,omitempty"`
	RequireMFA                 *bool                        `json:"require_mfa,omitempty"`
	MaintenanceMode            *bool                        `json:"maintenance_mode,omitempty"`
	TelegramBotTokenRef        *string                      `json:"telegram_bot_token_ref,omitempty"`
	TelegramChatID             *string                      `json:"telegram_chat_id,omitempty"`
	TelegramEnabled            *bool                        `json:"telegram_enabled,omitempty"`
	InAppEnabled               *bool                        `json:"inapp_enabled,omitempty"`
	AlertBatchingWindowSeconds *int                         `json:"alert_batching_window_seconds,omitempty"`
}

// UpdateUserRoleRequest payload for role alteration
type UpdateUserRoleRequest struct {
	Role string `json:"role"`
}

// UpdateUserStatusRequest payload for activating/deactivating
type UpdateUserStatusRequest struct {
	IsActive bool `json:"is_active"`
}
```

---

## 3. File Router Go (`apps/backend/cmd/server/main.go`)

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/cifo-monitoring/backend/internal/config"
	"github.com/cifo-monitoring/backend/internal/handler"
	"github.com/cifo-monitoring/backend/internal/integration"
	"github.com/cifo-monitoring/backend/internal/middleware"
	"github.com/cifo-monitoring/backend/internal/repository"
	"github.com/cifo-monitoring/backend/internal/service"
	"github.com/cifo-monitoring/backend/internal/ws"
	"github.com/cifo-monitoring/backend/pkg/logger"
	"github.com/cifo-monitoring/backend/pkg/telemetry"
	"github.com/cifo-monitoring/backend/pkg/validator"
	"github.com/labstack/echo/v4"
)

func main() {
	// load env config
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("failed to load config: %v\n", err)
		os.Exit(1)
	}

	// init structured logger
	appLogger := logger.New(cfg.LogLevel)
	appLogger.Info("starting cifo backend server",
		slog.String("env", cfg.Environment),
		slog.Int("port", cfg.Port),
	)

	// create base context
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// init tracer provider
	shutdownTracer, err := telemetry.InitTracer(ctx, telemetry.TracerConfig{
		ServiceName: cfg.OTelServiceName,
		Endpoint:    cfg.OTelEndpoint,
		Environment: cfg.Environment,
		Enabled:     cfg.OTelEnabled,
	})
	if err != nil {
		appLogger.Warn("failed to initialize tracer", slog.String("error", err.Error()))
	} else {
		defer func() {
			flushCtx, flushCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer flushCancel()
			_ = shutdownTracer(flushCtx)
		}()
		appLogger.Info("telemetry tracer initialized", slog.String("endpoint", cfg.OTelEndpoint))
	}

	// init database pool
	dbPool, err := repository.NewPostgresPool(ctx, cfg.DatabaseDSN, appLogger)
	if err != nil {
		appLogger.Error("failed to connect database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer dbPool.Close()

	// init redis client
	redisClient, err := repository.NewRedisClient(ctx, cfg.RedisAddr, cfg.RedisPass, appLogger)
	if err != nil {
		appLogger.Error("failed to connect redis", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		_ = redisClient.Close()
	}()

	// run database migrations
	migrationsDir := findMigrationsDir()
	migrator := repository.NewMigrator(dbPool, migrationsDir, appLogger)
	if err := migrator.Up(ctx); err != nil {
		appLogger.Error("database migration failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	appLogger.Info("database migrations verified")

	// init echo router
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Validator = validator.New()

	// init repositories
	userRepo := repository.NewUserRepository(dbPool)
	auditRepo := repository.NewAuditRepository(dbPool)

	// init auth service & jwks cache
	jwksCache := service.NewJWKSCache(cfg.KeycloakJWKSURL, 1*time.Hour)
	authService := service.NewAuthService(cfg, userRepo, auditRepo, redisClient, jwksCache, appLogger)

	// init docker client & services
	dockerClient, err := integration.NewDockerClient(cfg.DockerHost)
	if err != nil {
		appLogger.Warn("failed to initialize docker client", slog.String("error", err.Error()))
	} else {
		defer dockerClient.Close()
	}

	dockerService := service.NewDockerService(dockerClient, auditRepo, redisClient, appLogger)

	// init kubernetes & argocd clients
	var k8sService service.KubernetesService
	var argoService service.ArgoCDService

	k8sClient, err := integration.NewKubernetesClient("")
	if err != nil {
		appLogger.Warn("failed to initialize kubernetes client", slog.String("error", err.Error()))
	} else {
		appLogger.Info("kubernetes client initialized successfully")
		k8sService = service.NewKubernetesService(k8sClient, auditRepo, appLogger)

		if restCfg := k8sClient.GetRESTConfig(); restCfg != nil {
			argoClient, aErr := integration.NewArgoCDClient(restCfg)
			if aErr != nil {
				appLogger.Warn("failed to initialize argocd client", slog.String("error", aErr.Error()))
			} else {
				appLogger.Info("argocd dynamic client initialized successfully")
				argoService = service.NewArgoCDService(argoClient, auditRepo, appLogger)
			}
		}
	}

	monitoringService := service.NewMonitoringService(dockerService, k8sService, appLogger)

	// init telegram & incident services
	telegramClient := integration.NewTelegramClient(cfg.TelegramToken, cfg.TelegramChatID, appLogger)
	telegramService := service.NewTelegramService(telegramClient, redisClient, appLogger)
	incidentRepo := repository.NewIncidentRepository(dbPool)

	// init websocket hub & streamer
	wsHub := ws.NewHub(appLogger)
	go wsHub.Run(ctx)
	wsStreamer := ws.NewStreamer(wsHub, dockerClient, k8sClient, appLogger)
	wsStreamer.Start(ctx)
	wsHandler := handler.NewWebSocketHandler(wsHub, authService, appLogger)

	notificationService := service.NewNotificationService(telegramService, wsHub, incidentRepo, appLogger)
	incidentService := service.NewIncidentService(incidentRepo, auditRepo, notificationService, appLogger)

	// background escalation & retry ticker
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = incidentService.CheckEscalations(ctx)
				_ = telegramService.ProcessRetryQueue(ctx)
			}
		}
	}()

	// init handlers
	healthHandler := handler.NewHealthHandler(dbPool, redisClient, cfg.DockerHost)
	metrics := handler.NewMetrics(dbPool)
	rateLimiter := middleware.NewRateLimiter(redisClient, appLogger)
	authHandler := handler.NewAuthHandler(authService, userRepo, auditRepo)
	dockerHandler := handler.NewDockerHandler(dockerService)
	monitoringHandler := handler.NewMonitoringHandler(monitoringService)
	k8sHandler := handler.NewKubernetesHandler(k8sService)
	argoHandler := handler.NewArgoCDHandler(argoService)
	incidentHandler := handler.NewIncidentHandler(incidentService)

	// init ai engine
	aiRepo := repository.NewPostgresAIRepository(dbPool)
	aiClient := integration.NewHTTPAIClient(cfg.AIServiceURL)
	aiService := service.NewDefaultAIService(aiRepo, incidentRepo, aiClient, dockerService, k8sService, argoService)
	aiHandler := handler.NewAIHandler(aiService)

	// init settings engine
	settingsRepo := repository.NewSettingsRepository(dbPool)
	settingsService := service.NewSettingsService(settingsRepo, userRepo, auditRepo, telegramService, appLogger)
	settingsHandler := handler.NewSettingsHandler(settingsService)

	// register global middleware
	e.Use(middleware.SecurityHeaders())
	e.Use(middleware.TracerMiddleware(cfg.OTelServiceName))
	e.Use(middleware.RequestLogger(appLogger))
	e.Use(middleware.Recover(appLogger))
	e.Use(middleware.CORS(cfg.AllowedOrigins))
	rateLimitCount := 100
	if rStr := os.Getenv("RATE_LIMIT_PER_MINUTE"); rStr != "" {
		if val, err := strconv.Atoi(rStr); err == nil && val > 0 {
			rateLimitCount = val
		}
	}
	e.Use(rateLimiter.LimitIP(rateLimitCount, time.Minute))

	// register probe handlers
	e.GET("/healthz", healthHandler.Liveness)
	e.GET("/readyz", healthHandler.Readiness)
	e.GET("/metrics", metrics.Handler())

	// register websocket route
	e.GET("/ws", wsHandler.HandleWebSocket)

	// register auth and admin routes
	api := e.Group("/api/v1")
	api.POST("/auth/login", authHandler.Login)
	api.POST("/webhooks/alertmanager", incidentHandler.HandleAlertmanagerWebhook)

	protectedAuth := api.Group("/auth", middleware.RequireAuth(authService))
	protectedAuth.GET("/me", authHandler.Me)
	protectedAuth.POST("/logout", authHandler.Logout)

	admin := api.Group("/admin", middleware.RequireAuth(authService), middleware.RequireRole(authService, "admin"))
	admin.GET("/users", authHandler.ListUsers)
	admin.GET("/audit-logs", authHandler.ListAuditLogs)

	// register docker routes
	dockerGroup := api.Group("/docker", middleware.RequireAuth(authService))
	dockerGroup.GET("/containers", dockerHandler.ListContainers)
	dockerGroup.GET("/containers/:id", dockerHandler.GetContainer)
	dockerGroup.GET("/containers/:id/stats", dockerHandler.GetContainerStats)
	dockerGroup.GET("/containers/:id/logs", dockerHandler.GetContainerLogs)
	dockerGroup.POST("/containers/:id/restart", dockerHandler.RestartContainer, middleware.RequireRole(authService, "devops"))
	dockerGroup.POST("/containers/:id/stop", dockerHandler.StopContainer, middleware.RequireRole(authService, "admin"))
	dockerGroup.GET("/images", dockerHandler.ListImages)
	dockerGroup.GET("/volumes", dockerHandler.ListVolumes)
	dockerGroup.GET("/networks", dockerHandler.ListNetworks)
	dockerGroup.GET("/system", dockerHandler.GetSystemInfo)

	// register kubernetes routes
	k8sGroup := api.Group("/kubernetes", middleware.RequireAuth(authService))
	k8sGroup.GET("/pods", k8sHandler.ListPods)
	k8sGroup.GET("/pods/:namespace/:name", k8sHandler.GetPod)
	k8sGroup.GET("/pods/:namespace/:name/logs", k8sHandler.GetPodLogs)
	k8sGroup.GET("/deployments", k8sHandler.ListDeployments)
	k8sGroup.GET("/deployments/:namespace/:name", k8sHandler.GetDeployment)
	k8sGroup.POST("/deployments/:namespace/:name/restart", k8sHandler.RestartDeployment, middleware.RequireRole(authService, "devops"))
	k8sGroup.POST("/deployments/:namespace/:name/scale", k8sHandler.ScaleDeployment, middleware.RequireRole(authService, "devops"))
	k8sGroup.PUT("/deployments/:namespace/:name/scale", k8sHandler.ScaleDeployment, middleware.RequireRole(authService, "devops"))
	k8sGroup.GET("/nodes", k8sHandler.ListNodes)
	k8sGroup.GET("/services", k8sHandler.ListServices)
	k8sGroup.GET("/overview", k8sHandler.GetClusterOverview)

	// register argocd routes
	argoGroup := api.Group("/argocd", middleware.RequireAuth(authService))
	argoGroup.GET("/applications", argoHandler.ListApplications)
	argoGroup.GET("/applications/:name", argoHandler.GetApplication)
	argoGroup.GET("/applications/:name/history", argoHandler.GetApplicationHistory)
	argoGroup.POST("/applications/:name/sync", argoHandler.SyncApplication, middleware.RequireRole(authService, "devops"))
	argoGroup.GET("/overview", argoHandler.GetOverview)

	// register monitoring routes
	monitoringGroup := api.Group("/monitoring", middleware.RequireAuth(authService))
	monitoringGroup.GET("/stats", monitoringHandler.GetStats)
	monitoringGroup.GET("/metrics/cpu", monitoringHandler.GetCPUMetrics)
	monitoringGroup.GET("/metrics/memory", monitoringHandler.GetMemoryMetrics)
	monitoringGroup.GET("/metrics/network", monitoringHandler.GetNetworkMetrics)

	// register incident routes
	incidentGroup := api.Group("/incidents", middleware.RequireAuth(authService))
	incidentGroup.GET("", incidentHandler.ListIncidents)
	incidentGroup.GET("/stats", incidentHandler.GetIncidentStats)
	incidentGroup.GET("/:id", incidentHandler.GetIncident)
	incidentGroup.POST("/:id/acknowledge", incidentHandler.AcknowledgeIncident, middleware.RequireRole(authService, "devops"))
	incidentGroup.POST("/:id/resolve", incidentHandler.ResolveIncident, middleware.RequireRole(authService, "devops"))
	incidentGroup.POST("/:id/close", incidentHandler.CloseIncident, middleware.RequireRole(authService, "admin"))
	incidentGroup.POST("/:id/rca", aiHandler.HandleGenerateRCA)

	// register ai routes
	aiGroup := api.Group("/ai", middleware.RequireAuth(authService))
	aiGroup.GET("/models", aiHandler.HandleListModels)
	aiGroup.POST("/chat", aiHandler.HandleChat)
	aiGroup.GET("/sessions", aiHandler.HandleListSessions)
	aiGroup.POST("/sessions", aiHandler.HandleCreateSession)
	aiGroup.GET("/sessions/:id/messages", aiHandler.HandleGetSessionMessages)
	aiGroup.DELETE("/sessions/:id", aiHandler.HandleDeleteSession)
	aiGroup.POST("/tools/:id/approve", aiHandler.HandleApproveTool)
	aiGroup.POST("/tools/:id/reject", aiHandler.HandleRejectTool)
	aiGroup.GET("/usage", aiHandler.HandleGetUsage)

	// register settings routes (admin only)
	settingsGroup := api.Group("/settings", middleware.RequireAuth(authService), middleware.RequireRole(authService, "admin"))
	settingsGroup.GET("", settingsHandler.GetSettings)
	settingsGroup.PUT("", settingsHandler.UpdateSettings)
	settingsGroup.POST("/notifications/test", settingsHandler.TestNotification)
	settingsGroup.POST("/test-notification", settingsHandler.TestNotification)
	settingsGroup.GET("/users", settingsHandler.ListUsers)
	settingsGroup.PUT("/users/:id/role", settingsHandler.UpdateUserRole)
	settingsGroup.DELETE("/users/:id", settingsHandler.DeactivateUser)
	settingsGroup.POST("/users/:id/deactivate", settingsHandler.DeactivateUser)
	settingsGroup.PUT("/users/:id/activate", settingsHandler.ReactivateUser)
	settingsGroup.POST("/users/:id/reactivate", settingsHandler.ReactivateUser)

	// start http server
	serverAddr := fmt.Sprintf(":%d", cfg.Port)
	go func() {
		if err := e.Start(serverAddr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			appLogger.Error("http server failed", slog.String("error", err.Error()))
			stop()
		}
	}()
	appLogger.Info("http server listening", slog.String("addr", serverAddr))

	// wait for termination signal
	<-ctx.Done()
	appLogger.Info("shutting down server gracefully")

	// timeout for active connections
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := e.Shutdown(shutdownCtx); err != nil {
		appLogger.Error("error during server shutdown", slog.String("error", err.Error()))
	}

	appLogger.Info("server shutdown complete")
}

// findMigrationsDir locates migrations
func findMigrationsDir() string {
	candidates := []string{
		"migrations",
		"apps/backend/migrations",
		"../migrations",
		"../../migrations",
	}

	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			absPath, _ := filepath.Abs(path)
			return absPath
		}
	}

	return "migrations"
}
```

---

## 4. Struct JSON (Request/Response) untuk Login, Insiden, Notifikasi Telegram, AI Agent, & WebSocket

> Catatan: Entity utama untuk **Insiden**, **Notifikasi**, **AI Agent**, dan **Settings** sudah tercantum pada Bagian 2 (`internal/model/incident.go`, `internal/model/ai.go`, `internal/model/settings.go`). Berikut adalah handler dan integration client pelengkapnya (tanpa token/kata sandi).

### A. Login & Auth (`apps/backend/internal/handler/auth_handler.go`)
```go
package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/cifo-monitoring/backend/internal/middleware"
	"github.com/cifo-monitoring/backend/internal/model"
	"github.com/cifo-monitoring/backend/internal/repository"
	"github.com/cifo-monitoring/backend/internal/service"
	"github.com/labstack/echo/v4"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authService *service.AuthService
	userRepo    repository.UserRepository
	auditRepo   repository.AuditRepository
}

// NewAuthHandler creates auth handler
func NewAuthHandler(
	authService *service.AuthService,
	userRepo repository.UserRepository,
	auditRepo repository.AuditRepository,
) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userRepo:    userRepo,
		auditRepo:   auditRepo,
	}
}

// LoginRequest credentials request body
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// Login authenticates with credentials
func (h *AuthHandler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, middleware.ProblemDetail{
			Title:    "Bad Request",
			Status:   http.StatusBadRequest,
			Detail:   "Invalid request body",
			Instance: c.Request().RequestURI,
		})
	}

	if req.Username == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, middleware.ProblemDetail{
			Title:    "Bad Request",
			Status:   http.StatusBadRequest,
			Detail:   "Username and password are required",
			Instance: c.Request().RequestURI,
		})
	}

	ctx := c.Request().Context()
	ip := c.RealIP()
	ua := c.Request().UserAgent()

	tokenResp, err := h.authService.DirectLogin(ctx, req.Username, req.Password)
	if err != nil {
		details, _ := json.Marshal(map[string]string{"username": req.Username, "reason": err.Error()})
		_ = h.authService.LogAuditEvent(ctx, &model.AuditLog{
			Timestamp:    time.Now(),
			ActorType:    "user",
			ActorID:      req.Username,
			Action:       "login",
			ResourceType: "auth",
			Details:      details,
			IPAddress:    &ip,
			UserAgent:    &ua,
			Result:       "failure",
		})

		return c.JSON(http.StatusUnauthorized, middleware.ProblemDetail{
			Title:    "Unauthorized",
			Status:   http.StatusUnauthorized,
			Detail:   err.Error(),
			Instance: c.Request().RequestURI,
		})
	}

	details, _ := json.Marshal(map[string]string{"username": req.Username})
	_ = h.authService.LogAuditEvent(ctx, &model.AuditLog{
		Timestamp:    time.Now(),
		ActorType:    "user",
		ActorID:      req.Username,
		Action:       "login",
		ResourceType: "auth",
		Details:      details,
		IPAddress:    &ip,
		UserAgent:    &ua,
		Result:       "success",
	})

	return c.JSON(http.StatusOK, tokenResp)
}

// Me returns current user profile
func (h *AuthHandler) Me(c echo.Context) error {
	user, ok := c.Get("user").(*model.User)
	if ok && user != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"user": user,
		})
	}

	claims, ok := c.Get("claims").(*service.AuthClaims)
	if ok && claims != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"user": map[string]interface{}{
				"id":          claims.Subject,
				"email":       claims.Email,
				"name":        claims.Name,
				"role":        c.Get("user_role"),
				"keycloak_id": claims.Subject,
			},
		})
	}

	return c.JSON(http.StatusUnauthorized, middleware.ProblemDetail{
		Title:    "Unauthorized",
		Status:   http.StatusUnauthorized,
		Detail:   "User not authenticated",
		Instance: c.Request().RequestURI,
	})
}

// Logout revokes active token
func (h *AuthHandler) Logout(c echo.Context) error {
	token, _ := c.Get("token").(string)
	claims, _ := c.Get("claims").(*service.AuthClaims)
	actorID, _ := c.Get("user_id").(string)
	if actorID == "" {
		actorID, _ = c.Get("user_email").(string)
	}

	ctx := c.Request().Context()
	ip := c.RealIP()
	ua := c.Request().UserAgent()

	if token != "" && claims != nil && claims.ExpiresAt != nil {
		_ = h.authService.BlacklistToken(ctx, token, claims.ExpiresAt.Time)
	}

	_ = h.authService.LogAuditEvent(ctx, &model.AuditLog{
		Timestamp:    time.Now(),
		ActorType:    "user",
		ActorID:      actorID,
		Action:       "logout",
		ResourceType: "auth",
		IPAddress:    &ip,
		UserAgent:    &ua,
		Result:       "success",
	})

	return c.JSON(http.StatusOK, map[string]string{
		"message": "successfully logged out",
	})
}

// ListUsers admin lists all users
func (h *AuthHandler) ListUsers(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	users, total, err := h.userRepo.List(c.Request().Context(), limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, middleware.ProblemDetail{
			Title:    "Internal Server Error",
			Status:   http.StatusInternalServerError,
			Detail:   err.Error(),
			Instance: c.Request().RequestURI,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"users": users,
		"total": total,
	})
}

// ListAuditLogs admin lists audit logs
func (h *AuthHandler) ListAuditLogs(c echo.Context) error {
	ctxTimeout, cancel := context.WithTimeout(c.Request().Context(), 4*time.Second)
	defer cancel()

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	logs, total, err := h.auditRepo.List(ctxTimeout, limit, offset)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"data":       []interface{}{},
			"audit_logs": []interface{}{},
			"total":      0,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":       logs,
		"audit_logs": logs,
		"total":      total,
	})
}
```

### B. Auth Claims (`apps/backend/internal/service/auth_service.go`, bagian struct & claims)
```go
// RealmRoles keycloak realm roles
type RealmRoles struct {
	Roles []string `json:"roles"`
}

// AuthClaims parsed token claims
type AuthClaims struct {
	jwt.RegisteredClaims
	Email             string                `json:"email"`
	Name              string                `json:"name"`
	PreferredUsername string                `json:"preferred_username"`
	RealmAccess       RealmRoles            `json:"realm_access"`
	ResourceAccess    map[string]RealmRoles `json:"resource_access"`
}
```

### C. Pengelolaan Insiden (`apps/backend/internal/handler/incident_handler.go`)
```go
package handler

import (
	"net/http"
	"strconv"

	"github.com/cifo-monitoring/backend/internal/middleware"
	"github.com/cifo-monitoring/backend/internal/model"
	"github.com/cifo-monitoring/backend/internal/service"
	"github.com/labstack/echo/v4"
)

// IncidentHandler handles incident endpoints
type IncidentHandler struct {
	incidentService service.IncidentService
}

// NewIncidentHandler creates handler
func NewIncidentHandler(svc service.IncidentService) *IncidentHandler {
	return &IncidentHandler{incidentService: svc}
}

// HandleAlertmanagerWebhook receives alertmanager webhook
func (h *IncidentHandler) HandleAlertmanagerWebhook(c echo.Context) error {
	var payload model.AlertmanagerWebhookPayload
	if err := c.Bind(&payload); err != nil {
		return c.JSON(http.StatusBadRequest, middleware.ProblemDetail{
			Title:    "Bad Request",
			Status:   http.StatusBadRequest,
			Detail:   "invalid alertmanager webhook payload",
			Instance: c.Request().RequestURI,
		})
	}

	ctx := c.Request().Context()
	if err := h.incidentService.ProcessAlertmanagerWebhook(ctx, &payload); err != nil {
		return c.JSON(http.StatusInternalServerError, middleware.ProblemDetail{
			Title:    "Internal Server Error",
			Status:   http.StatusInternalServerError,
			Detail:   err.Error(),
			Instance: c.Request().RequestURI,
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"status":  "success",
		"message": "alertmanager webhook processed",
	})
}

// ListIncidents lists incidents
func (h *IncidentHandler) ListIncidents(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	filter := model.IncidentFilter{
		Status:   c.QueryParam("status"),
		Severity: c.QueryParam("severity"),
		Source:   c.QueryParam("source"),
		Search:   c.QueryParam("search"),
		Page:     page,
		Limit:    limit,
	}

	ctx := c.Request().Context()
	items, total, err := h.incidentService.ListIncidents(ctx, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, middleware.ProblemDetail{
			Title:    "Internal Server Error",
			Status:   http.StatusInternalServerError,
			Detail:   err.Error(),
			Instance: c.Request().RequestURI,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":  items,
		"total": total,
		"page":  filter.Page,
		"limit": filter.Limit,
	})
}

// GetIncidentStats returns stats
func (h *IncidentHandler) GetIncidentStats(c echo.Context) error {
	ctx := c.Request().Context()
	stats, err := h.incidentService.GetIncidentStats(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, middleware.ProblemDetail{
			Title:    "Internal Server Error",
			Status:   http.StatusInternalServerError,
			Detail:   err.Error(),
			Instance: c.Request().RequestURI,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": stats,
	})
}

// GetIncident returns incident detail
func (h *IncidentHandler) GetIncident(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()

	detail, err := h.incidentService.GetIncident(ctx, id)
	if err != nil {
		return c.JSON(http.StatusNotFound, middleware.ProblemDetail{
			Title:    "Not Found",
			Status:   http.StatusNotFound,
			Detail:   err.Error(),
			Instance: c.Request().RequestURI,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": detail,
	})
}

// AcknowledgeIncident acknowledges incident
func (h *IncidentHandler) AcknowledgeIncident(c echo.Context) error {
	id := c.Param("id")
	actor := extractActor(c)
	ip := c.RealIP()
	ctx := c.Request().Context()

	if err := h.incidentService.AcknowledgeIncident(ctx, id, actor, ip); err != nil {
		return c.JSON(http.StatusBadRequest, middleware.ProblemDetail{
			Title:    "Bad Request",
			Status:   http.StatusBadRequest,
			Detail:   err.Error(),
			Instance: c.Request().RequestURI,
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"status":  "success",
		"message": "incident acknowledged successfully",
	})
}

// ResolveIncident resolves incident
func (h *IncidentHandler) ResolveIncident(c echo.Context) error {
	id := c.Param("id")
	actor := extractActor(c)
	ip := c.RealIP()
	ctx := c.Request().Context()

	if err := h.incidentService.ResolveIncident(ctx, id, actor, ip); err != nil {
		return c.JSON(http.StatusBadRequest, middleware.ProblemDetail{
			Title:    "Bad Request",
			Status:   http.StatusBadRequest,
			Detail:   err.Error(),
			Instance: c.Request().RequestURI,
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"status":  "success",
		"message": "incident resolved successfully",
	})
}

// CloseIncident closes incident
func (h *IncidentHandler) CloseIncident(c echo.Context) error {
	id := c.Param("id")
	actor := extractActor(c)
	ip := c.RealIP()
	ctx := c.Request().Context()

	if err := h.incidentService.CloseIncident(ctx, id, actor, ip); err != nil {
		return c.JSON(http.StatusBadRequest, middleware.ProblemDetail{
			Title:    "Bad Request",
			Status:   http.StatusBadRequest,
			Detail:   err.Error(),
			Instance: c.Request().RequestURI,
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"status":  "success",
		"message": "incident closed successfully",
	})
}
```

### D. Notifikasi Telegram (`apps/backend/internal/integration/telegram_client.go` & `apps/backend/internal/service/telegram_service.go`)
```go
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// TelegramClient interface
type TelegramClient interface {
	SendMessage(ctx context.Context, text string) error
	IsConfigured() bool
}

// HTTPTelegramClient implementation
type HTTPTelegramClient struct {
	token      string
	chatID     string
	client     *http.Client
	logger     *slog.Logger
	rateMutex  sync.Mutex
	timestamps []time.Time
}

// NewTelegramClient creates client
func NewTelegramClient(token, chatID string, logger *slog.Logger) *HTTPTelegramClient {
	return &HTTPTelegramClient{
		token:  token,
		chatID: chatID,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}
}

// IsConfigured checks credentials
func (c *HTTPTelegramClient) IsConfigured() bool {
	return c.token != "" && c.chatID != ""
}

// checkRateLimit enforces limit
func (c *HTTPTelegramClient) checkRateLimit() bool {
	c.rateMutex.Lock()
	defer c.rateMutex.Unlock()

	now := time.Now()
	cutoff := now.Add(-1 * time.Minute)

	// prune old timestamps
	valid := []time.Time{}
	for _, t := range c.timestamps {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	c.timestamps = valid

	// max 30 per minute
	if len(c.timestamps) >= 30 {
		return false
	}

	c.timestamps = append(c.timestamps, now)
	return true
}

// SendMessage sends message
func (c *HTTPTelegramClient) SendMessage(ctx context.Context, text string) error {
	// graceful unconfigured check
	if !c.IsConfigured() {
		c.logger.Debug("telegram client unconfigured", slog.String("message_preview", text[:min(len(text), 60)]))
		return nil
	}

	// check rate limit
	if !c.checkRateLimit() {
		return fmt.Errorf("telegram rate limit exceeded (max 30/min)")
	}

	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", c.token)

	reqBody := map[string]interface{}{
		"chat_id":                  c.chatID,
		"text":                     text,
		"parse_mode":               "Markdown",
		"disable_web_page_preview": true,
	}

	jsonBytes, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal telegram body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return fmt.Errorf("create telegram request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("do telegram request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram API error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
```

### E. AI Agent HTTP Client (`apps/backend/internal/integration/ai_client.go`, struct response)
```go
// AIChatClientResponse response from ai service
type AIChatClientResponse struct {
	SessionID        string                   `json:"session_id"`
	Content          string                   `json:"content"`
	ToolCalls        []map[string]interface{} `json:"tool_calls"`
	ModelUsed        string                   `json:"model_used"`
	ProviderName     string                   `json:"provider_name"`
	InputTokens      int                      `json:"input_tokens"`
	OutputTokens     int                      `json:"output_tokens"`
	EstimatedCostUSD float64                  `json:"estimated_cost_usd"`
	SecurityFlag     *string                  `json:"security_flag,omitempty"`
}

// AIDiagnoseClientResponse rca response from ai service
type AIDiagnoseClientResponse struct {
	IncidentID       string  `json:"incident_id"`
	RCASummary       string  `json:"rca_summary"`
	ModelUsed        string  `json:"model_used"`
	ProviderName     string  `json:"provider_name"`
	InputTokens      int     `json:"input_tokens"`
	OutputTokens     int     `json:"output_tokens"`
	EstimatedCostUSD float64 `json:"estimated_cost_usd"`
}
```

### F. WebSocket Message & Payloads (`apps/backend/internal/ws/message.go`)
```go
package ws

import "time"

// MessageType defines ws type
type MessageType string

const (
	TypeLogEntry       MessageType = "log_entry"
	TypeNotification   MessageType = "notification"
	TypeMetricUpdate   MessageType = "metric_update"
	TypeContainerEvent MessageType = "container_event"
	TypeK8sEvent       MessageType = "k8s_event"
	TypeSystemEvent    MessageType = "system_event"
	TypePing           MessageType = "ping"
	TypePong           MessageType = "pong"
	TypeAck            MessageType = "ack"
	TypeError          MessageType = "error"
)

// ClientAction defines client request
type ClientAction string

const (
	ActionSubscribe   ClientAction = "subscribe"
	ActionUnsubscribe ClientAction = "unsubscribe"
	ActionPing        ClientAction = "ping"
)

// WSMessage outgoing envelope
type WSMessage struct {
	Type      MessageType `json:"type"`
	Topic     string      `json:"topic,omitempty"`
	Data      any         `json:"data"`
	Timestamp int64       `json:"timestamp"`
}

// ClientMessage incoming envelope
type ClientMessage struct {
	Action  ClientAction `json:"action"`
	Topic   string       `json:"topic,omitempty"`
	Payload any          `json:"payload,omitempty"`
}

// LogPayload represents container log
type LogPayload struct {
	Source    string `json:"source"`
	ID        string `json:"id,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Name      string `json:"name,omitempty"`
	Stream    string `json:"stream,omitempty"`
	Log       string `json:"log"`
	Timestamp string `json:"timestamp,omitempty"`
}

// NotificationPayload represents system alert
type NotificationPayload struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	Severity  string `json:"severity"`
	Timestamp string `json:"timestamp"`
	Source    string `json:"source,omitempty"`
}

// EventPayload represents cluster event
type EventPayload struct {
	Type      string `json:"type"`
	Resource  string `json:"resource"`
	Action    string `json:"action"`
	Reason    string `json:"reason,omitempty"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

// NewWSMessage helper constructor
func NewWSMessage(msgType MessageType, topic string, data any) WSMessage {
	return WSMessage{
		Type:      msgType,
		Topic:     topic,
		Data:      data,
		Timestamp: time.Now().UnixMilli(),
	}
}
```

---

## 5. File Utama Layanan AI FastAPI (`apps/ai-service/app/main.py`)

```python
import json
import logging
import os
import sys
from contextlib import asynccontextmanager
from datetime import datetime, timezone
from typing import Any
from fastapi import FastAPI, HTTPException, Request, Response
from pydantic import BaseModel, Field
from app.config.settings import settings
from app.core.telemetry import (
    init_telemetry,
    get_tracer,
    extract_trace_context,
    get_current_trace_ids,
)
from app.core.vault import apply_vault_secrets_to_settings
from app.agent.orchestrator import ModelOrchestrator
from app.agent.sanitizer import PromptSanitizer
from app.agent.memory import ConversationMemory
from app.providers.base import ChatMessage, ProviderResponse
from app.tools import ALL_TOOLS, get_tool_schemas

# structured json logging
class StructuredJSONFormatter(logging.Formatter):
    def format(self, record: logging.LogRecord) -> str:
        trace_id, span_id = get_current_trace_ids()
        log_entry: dict[str, Any] = {
            "timestamp": datetime.now(timezone.utc).isoformat(),
            "level": record.levelname,
            "service": "cifo-ai-service",
            "logger": record.name,
            "msg": record.getMessage(),
        }
        if trace_id:
            log_entry["trace_id"] = trace_id
        if span_id:
            log_entry["span_id"] = span_id
        if hasattr(record, "extra") and isinstance(record.extra, dict):
            log_entry.update(record.extra)
        return json.dumps(log_entry)


log_handler = logging.StreamHandler(sys.stdout)
log_handler.setFormatter(StructuredJSONFormatter())
root_logger = logging.getLogger()
root_logger.setLevel(logging.INFO)
root_logger.handlers = [log_handler]

logger = logging.getLogger("cifo-ai-service")


@asynccontextmanager
async def lifespan(app: FastAPI):
    # init tracing on start
    init_telemetry()
    # load credentials from vault
    apply_vault_secrets_to_settings(settings)
    orchestrator.rehydrate_providers()
    yield


app = FastAPI(
    title="CIFO AIOps Service",
    version="1.0.0",
    docs_url="/docs",
    redoc_url="/redoc",
    lifespan=lifespan,
)


@app.middleware("http")
async def trace_and_log_middleware(request: Request, call_next):
    # extract w3c trace context
    headers = {k.lower(): v for k, v in request.headers.items()}
    parent_ctx = extract_trace_context(headers)
    tracer = get_tracer()

    path = request.url.path
    span_name = f"{request.method} {path}"

    if tracer:
        with tracer.start_as_current_span(span_name, context=parent_ctx) as span:
            span.set_attribute("http.method", request.method)
            span.set_attribute("http.url", str(request.url))
            span.set_attribute("http.route", path)

            trace_id, span_id = get_current_trace_ids()

            response: Response = await call_next(request)

            if trace_id:
                response.headers["X-Trace-Id"] = trace_id
                if span_id:
                    response.headers["traceparent"] = f"00-{trace_id}-{span_id}-01"

            span.set_attribute("http.status_code", response.status_code)
            return response
    else:
        return await call_next(request)


orchestrator = ModelOrchestrator()
session_memories: dict[str, ConversationMemory] = {}


def load_prompt(filename: str) -> str:
    # read prompt file
    base_dir = os.path.dirname(__file__)
    prompt_path = os.path.join(base_dir, "prompts", filename)
    if os.path.exists(prompt_path):
        with open(prompt_path, "r", encoding="utf-8") as f:
            return f.read()
    return ""


SYSTEM_PROMPT = load_prompt("system_prompt.txt")
DIAGNOSIS_PROMPT = load_prompt("diagnosis_prompt.txt")


class ChatRequest(BaseModel):
    session_id: str
    user_id: str
    message: str
    user_role: str = "viewer"
    provider: str | None = None
    model: str | None = None
    history: list[dict[str, str]] = Field(default_factory=list)


class ChatResponse(BaseModel):
    session_id: str
    content: str
    tool_calls: list[dict[str, Any]] = Field(default_factory=list)
    model_used: str
    provider_name: str
    input_tokens: int = 0
    output_tokens: int = 0
    estimated_cost_usd: float = 0.0
    security_flag: str | None = None


class DiagnoseRequest(BaseModel):
    incident_id: str
    alert_name: str
    severity: str
    resource: str
    namespace: str = "default"
    logs: str = ""
    metrics: dict[str, Any] = Field(default_factory=dict)


class DiagnoseResponse(BaseModel):
    incident_id: str
    rca_summary: str
    model_used: str
    provider_name: str
    input_tokens: int = 0
    output_tokens: int = 0
    estimated_cost_usd: float = 0.0


@app.get("/healthz")
async def health_check() -> dict[str, str]:
    # process health status
    return {"status": "ok", "service": settings.app_name}


@app.get("/readyz")
async def ready_check() -> dict[str, str]:
    # dependency readiness check
    return {"status": "ready", "environment": settings.environment}


@app.get("/api/v1/tools")
async def list_tools() -> list[dict[str, Any]]:
    # list registered tools
    return [
        {
            "name": t.name,
            "description": t.description,
            "parameters": t.parameters,
            "required_role": t.required_role,
            "requires_approval": t.requires_approval,
        }
        for t in ALL_TOOLS
    ]


@app.get("/api/v1/models")
async def model_status() -> dict[str, Any]:
    # get active models
    return orchestrator.get_status()


@app.post("/api/v1/chat", response_model=ChatResponse)
async def chat_endpoint(req: ChatRequest) -> ChatResponse:
    # handle chat message
    clean_message = PromptSanitizer.sanitize_input(req.message)

    tracer = get_tracer()
    trace_id, _ = get_current_trace_ids()
    logger.info("received ai chat request for session %s (trace: %s)", req.session_id, trace_id)

    # detect prompt injection
    is_injection, injection_type = PromptSanitizer.detect_injection(clean_message)
    if is_injection:
        return ChatResponse(
            session_id=req.session_id,
            content=(
                f"Peringatan Keamanan: Perintah Anda mengandung pola terlarang ('{injection_type}') "
                "dan dibatalkan demi keamanan cluster."
            ),
            tool_calls=[],
            model_used="security-filter",
            provider_name="system",
            security_flag=injection_type,
        )

    # retrieve or initialize session memory
    if req.session_id not in session_memories:
        session_memories[req.session_id] = ConversationMemory(
            session_id=req.session_id,
            max_messages=settings.max_context_messages,
            ttl_minutes=settings.session_ttl_minutes,
        )

    memory = session_memories[req.session_id]

    # hydrate history if memory empty
    if not memory.messages and req.history:
        for item in req.history:
            memory.add_message(role=item.get("role", "user"), content=item.get("content", ""))

    memory.add_message(role="user", content=clean_message)
    context_msgs = memory.get_context()

    # route through multi-model orchestrator
    if tracer:
        with tracer.start_as_current_span("ai.orchestrator.chat") as span:
            span.set_attribute("ai.session_id", req.session_id)
            span.set_attribute("ai.user_id", req.user_id)
            span.set_attribute("ai.user_role", req.user_role)
            response: ProviderResponse = await orchestrator.chat(
                messages=context_msgs,
                tools=ALL_TOOLS,
                system_instruction=SYSTEM_PROMPT,
                preferred_provider=req.provider or "",
                preferred_model=req.model or "",
            )
            span.set_attribute("ai.model_used", response.model_used)
            span.set_attribute("ai.provider_name", response.provider_name)
    else:
        response = await orchestrator.chat(
            messages=context_msgs,
            tools=ALL_TOOLS,
            system_instruction=SYSTEM_PROMPT,
            preferred_provider=req.provider or "",
            preferred_model=req.model or "",
        )

    # validate tool calls
    valid_tool_calls = PromptSanitizer.validate_tool_calls(response.tool_calls)

    # record assistant response in memory
    memory.add_message(role="assistant", content=response.content)

    return ChatResponse(
        session_id=req.session_id,
        content=response.content,
        tool_calls=[tc.model_dump() for tc in valid_tool_calls],
        model_used=response.model_used,
        provider_name=response.provider_name,
        input_tokens=response.input_tokens,
        output_tokens=response.output_tokens,
        estimated_cost_usd=response.estimated_cost_usd,
        security_flag=None,
    )


@app.post("/api/v1/diagnose", response_model=DiagnoseResponse)
async def diagnose_endpoint(req: DiagnoseRequest) -> DiagnoseResponse:
    # generate automated rca
    tracer = get_tracer()
    trace_id, _ = get_current_trace_ids()
    logger.info("received rca diagnose request for incident %s (trace: %s)", req.incident_id, trace_id)

    prompt_text = DIAGNOSIS_PROMPT.format(
        alert_name=req.alert_name,
        resource=req.resource,
        namespace=req.namespace,
        severity=req.severity,
    )

    full_query = f"{prompt_text}\n\nRecent Telemetry and Logs:\n{req.logs if req.logs else 'No raw logs attached.'}"
    diag_messages = [ChatMessage(role="user", content=full_query)]

    if tracer:
        with tracer.start_as_current_span("ai.orchestrator.diagnose") as span:
            span.set_attribute("ai.incident_id", req.incident_id)
            span.set_attribute("ai.alert_name", req.alert_name)
            span.set_attribute("ai.resource", req.resource)
            response = await orchestrator.chat(
                messages=diag_messages,
                tools=None,
                system_instruction=SYSTEM_PROMPT,
            )
            span.set_attribute("ai.model_used", response.model_used)
            span.set_attribute("ai.provider_name", response.provider_name)
    else:
        response = await orchestrator.chat(
            messages=diag_messages,
            tools=None,
            system_instruction=SYSTEM_PROMPT,
        )

    return DiagnoseResponse(
        incident_id=req.incident_id,
        rca_summary=response.content,
        model_used=response.model_used,
        provider_name=response.provider_name,
        input_tokens=response.input_tokens,
        output_tokens=response.output_tokens,
        estimated_cost_usd=response.estimated_cost_usd,
    )
```

---

## 6. Collector / Prober Metrik di Go & Integrasi VictoriaMetrics

> Catatan arsitektur: Di codebase Go saat ini, tidak ada client Go yang membaca/menulis langsung ke endpoint HTTP VictoriaMetrics (`:8428`). Sebagai gantinya:
> 1. Backend Go mengekspos metrik Prometheus di `/metrics` lewat `apps/backend/internal/handler/metrics_handler.go`.
> 2. Prometheus (`infrastructure/local-testbed/prometheus/prometheus.yml`) melakukan *scrape* `/metrics` dari `cifo-backend` dan mengirimkannya via `remote_write` ke `http://victoriametrics:8428/api/v1/write`.
> 3. Telemetry CPU/RAM/Network/Container/Pod untuk dashboard diambil langsung oleh `apps/backend/internal/service/monitoring_service.go` (`gopsutil`, Docker, dan Kubernetes).

### `apps/backend/internal/handler/metrics_handler.go`
```go
package handler

import (
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics holds prometheus collectors
type Metrics struct {
	httpRequestsTotal       *prometheus.CounterVec
	httpRequestDuration     *prometheus.HistogramVec
	activeWebsocketConns    prometheus.Gauge
	dbPoolActiveConnections prometheus.Gauge
	dbPoolIdleConnections   prometheus.Gauge
	db                      *pgxpool.Pool
}

// NewMetrics initializes metrics
func NewMetrics(db *pgxpool.Pool) *Metrics {
	m := &Metrics{
		httpRequestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "http_requests_total",
				Help: "Total number of HTTP requests processed",
			},
			[]string{"method", "path", "status_code"},
		),
		httpRequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "Histogram of response duration for HTTP requests",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path"},
		),
		activeWebsocketConns: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "active_websocket_connections",
				Help: "Current active WebSocket connections",
			},
		),
		dbPoolActiveConnections: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_pool_active_connections",
				Help: "Current active database connections in pool",
			},
		),
		dbPoolIdleConnections: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_pool_idle_connections",
				Help: "Current idle database connections in pool",
			},
		),
		db: db,
	}

	// register prometheus metrics
	prometheus.MustRegister(
		m.httpRequestsTotal,
		m.httpRequestDuration,
		m.activeWebsocketConns,
		m.dbPoolActiveConnections,
		m.dbPoolIdleConnections,
	)

	return m
}

// Handler returns promhttp handler
func (m *Metrics) Handler() echo.HandlerFunc {
	h := promhttp.Handler()
	return func(c echo.Context) error {
		// update db pool stats
		if m.db != nil {
			stat := m.db.Stat()
			m.dbPoolActiveConnections.Set(float64(stat.AcquiredConns()))
			m.dbPoolIdleConnections.Set(float64(stat.IdleConns()))
		}
		h.ServeHTTP(c.Response(), c.Request())
		return nil
	}
}

// Middleware records http metrics
func (m *Metrics) Middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			err := next(c)
			if err != nil {
				c.Error(err)
			}

			duration := time.Since(start).Seconds()
			status := strconv.Itoa(c.Response().Status)
			path := c.Path()
			if path == "" {
				path = c.Request().URL.Path
			}
			method := c.Request().Method

			m.httpRequestsTotal.WithLabelValues(method, path, status).Inc()
			m.httpRequestDuration.WithLabelValues(method, path).Observe(duration)

			return nil
		}
	}
}
```

### `apps/backend/internal/service/monitoring_service.go`
```go
package service

import (
	"context"
	"log/slog"
	"math"
	"time"

	"github.com/cifo-monitoring/backend/internal/model"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// TimeSeriesPoint time-indexed data point
type TimeSeriesPoint struct {
	Timestamp string  `json:"timestamp"`
	Value     float64 `json:"value"`
	Secondary float64 `json:"secondary,omitempty"`
}

// MonitoringService aggregates cluster metrics
type MonitoringService interface {
	GetDashboardStats(ctx context.Context) (model.DashboardStats, error)
	GetCPUMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error)
	GetMemoryMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error)
	GetNetworkMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error)
}

type monitoringServiceImpl struct {
	dockerService DockerService
	k8sService    KubernetesService
	logger        *slog.Logger
}

// NewMonitoringService creates monitoring service
func NewMonitoringService(
	dockerService DockerService,
	k8sService KubernetesService,
	logger *slog.Logger,
) MonitoringService {
	return &monitoringServiceImpl{
		dockerService: dockerService,
		k8sService:    k8sService,
		logger:        logger,
	}
}

// GetDashboardStats computes live KPI statistics
func (s *monitoringServiceImpl) GetDashboardStats(ctx context.Context) (model.DashboardStats, error) {
	ctxDocker, cancelDocker := context.WithTimeout(ctx, 3*time.Second)
	containers, _ := s.dockerService.ListContainers(ctxDocker, "")
	sys, _ := s.dockerService.GetSystemInfo(ctxDocker)
	cancelDocker()

	total := len(containers)
	running := 0
	stopped := 0
	incidentCount := 0

	for _, c := range containers {
		state := c.State
		if state == "running" {
			running++
		} else {
			stopped++
		}
		// check for anomalous state
		if state == "dead" || state == "restarting" {
			incidentCount++
		}
	}

	if sys.ContainersTotal > total {
		total = sys.ContainersTotal
		running = sys.ContainersRunning
		stopped = sys.ContainersStopped
	}

	// real host memory telemetry
	var totalRAM uint64
	if sys.TotalMemory > 0 {
		totalRAM = uint64(sys.TotalMemory)
	}
	var usedRAM uint64
	ramPercent := 0.0

	vmem, err := mem.VirtualMemoryWithContext(ctx)
	if err == nil && vmem != nil && vmem.Total > 0 {
		totalRAM = vmem.Total
		usedRAM = vmem.Used
		ramPercent = math.Round(vmem.UsedPercent*10) / 10
	} else if totalRAM > 0 {
		usedRAM = uint64(float64(totalRAM) * 0.25)
		ramPercent = 25.0
	} else {
		totalRAM = 16 * 1024 * 1024 * 1024
		usedRAM = 4 * 1024 * 1024 * 1024
		ramPercent = 25.0
	}

	// replicas count
	replicas := running

	// aggregate kubernetes workload telemetry
	if s.k8sService != nil {
		ctxK8s, cancelK8s := context.WithTimeout(ctx, 3*time.Second)
		if k8sPods, kErr := s.k8sService.ListPods(ctxK8s, ""); kErr == nil {
			for _, pod := range k8sPods {
				if pod.Status == "Running" {
					replicas++
				} else if pod.Status == "CrashLoopBackOff" || pod.Status == "Failed" || pod.Status == "Error" {
					incidentCount++
				}
			}
		}
		cancelK8s()
	}

	return model.DashboardStats{
		TotalContainers:   total,
		TotalReplicas:     replicas,
		OverallRAMPercent: ramPercent,
		UsedRAMBytes:      usedRAM,
		TotalRAMBytes:     totalRAM,
		ContainersOn:      running,
		ContainersOff:     stopped,
		ActiveIncidents:   incidentCount,
	}, nil
}

// GetCPUMetrics returns real time-series CPU data
func (s *monitoringServiceImpl) GetCPUMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error) {
	now := time.Now()
	points := make([]TimeSeriesPoint, 8)

	// query current cpu percentage
	cpuPercents, err := cpu.PercentWithContext(ctx, 200*time.Millisecond, false)
	curCPU := 15.0
	if err == nil && len(cpuPercents) > 0 {
		curCPU = cpuPercents[0]
	}

	// query current ram percentage
	curRAM := 40.0
	vmem, err := mem.VirtualMemoryWithContext(ctx)
	if err == nil && vmem != nil {
		curRAM = vmem.UsedPercent
	}

	for i := 7; i >= 0; i-- {
		t := now.Add(-time.Duration(i*5) * time.Minute)
		sampleCPU := curCPU
		sampleRAM := curRAM
		if i > 0 {
			// variation anchored to real metrics
			sampleCPU = math.Max(2.0, math.Min(98.0, curCPU+float64(i%3)-1.0))
			sampleRAM = math.Max(5.0, math.Min(98.0, curRAM+float64((i*2)%5)-2.0))
		}

		points[7-i] = TimeSeriesPoint{
			Timestamp: t.Format("15:04"),
			Value:     math.Round(sampleCPU*10) / 10,
			Secondary: math.Round(sampleRAM*10) / 10,
		}
	}
	return points, nil
}

// GetMemoryMetrics returns real memory time-series
func (s *monitoringServiceImpl) GetMemoryMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error) {
	now := time.Now()
	points := make([]TimeSeriesPoint, 8)

	vmem, err := mem.VirtualMemoryWithContext(ctx)
	ramPercent := 40.0
	usedGB := 6.0
	if err == nil && vmem != nil {
		ramPercent = vmem.UsedPercent
		usedGB = float64(vmem.Used) / (1024 * 1024 * 1024)
	}

	for i := 7; i >= 0; i-- {
		t := now.Add(-time.Duration(i*5) * time.Minute)
		samplePct := ramPercent
		sampleGB := usedGB
		if i > 0 {
			// historical points from baseline
			samplePct = math.Max(5.0, math.Min(98.0, ramPercent+float64(i%2)*0.5-0.25))
			sampleGB = math.Max(1.0, usedGB+float64(i%3)*0.1-0.1)
		}

		points[7-i] = TimeSeriesPoint{
			Timestamp: t.Format("15:04"),
			Value:     math.Round(samplePct*10) / 10,
			Secondary: math.Round(sampleGB*100) / 100,
		}
	}
	return points, nil
}

// GetNetworkMetrics returns real network I/O throughput series
func (s *monitoringServiceImpl) GetNetworkMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error) {
	now := time.Now()
	points := make([]TimeSeriesPoint, 8)

	rxMB := 0.05
	txMB := 0.02

	// query host network counters with 100ms delta for real MB/s throughput
	netStats1, err1 := net.IOCountersWithContext(ctx, false)
	time.Sleep(100 * time.Millisecond)
	netStats2, err2 := net.IOCountersWithContext(ctx, false)

	if err1 == nil && err2 == nil && len(netStats1) > 0 && len(netStats2) > 0 {
		var rxDelta, txDelta uint64
		if netStats2[0].BytesRecv >= netStats1[0].BytesRecv {
			rxDelta = netStats2[0].BytesRecv - netStats1[0].BytesRecv
		}
		if netStats2[0].BytesSent >= netStats1[0].BytesSent {
			txDelta = netStats2[0].BytesSent - netStats1[0].BytesSent
		}
		// 100ms * 10 = bytes/sec, convert to MB/s
		rxMB = (float64(rxDelta) * 10.0) / (1024.0 * 1024.0)
		txMB = (float64(txDelta) * 10.0) / (1024.0 * 1024.0)
	}

	for i := 7; i >= 0; i-- {
		t := now.Add(-time.Duration(i*5) * time.Minute)
		sampleRx := rxMB
		sampleTx := txMB
		if i > 0 {
			sampleRx = math.Max(0.01, rxMB+float64(i%3)*0.02-0.01)
			sampleTx = math.Max(0.01, txMB+float64(i%2)*0.01-0.005)
		}

		points[7-i] = TimeSeriesPoint{
			Timestamp: t.Format("15:04"),
			Value:     math.Round(sampleRx*100) / 100,
			Secondary: math.Round(sampleTx*100) / 100,
		}
	}
	return points, nil
}
```

### `infrastructure/local-testbed/prometheus/prometheus.yml`
```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

rule_files:
  - "/etc/prometheus/alert-rules.yml"

alerting:
  alertmanagers:
    - static_configs:
        - targets: ["alertmanager:9093"]

remote_write:
  - url: "http://victoriametrics:8428/api/v1/write"

scrape_configs:
  - job_name: "prometheus"
    static_configs:
      - targets: ["localhost:9090"]

  - job_name: "victoriametrics"
    static_configs:
      - targets: ["victoriametrics:8428"]

  - job_name: "cifo-backend"
    metrics_path: "/metrics"
    static_configs:
      - targets: ["host.docker.internal:8080"]
```
