package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/cifo-monitoring/backend/internal/integration"
	"github.com/cifo-monitoring/backend/internal/model"
	"github.com/cifo-monitoring/backend/internal/repository"
	"github.com/cifo-monitoring/backend/pkg/apperror"

	"github.com/google/uuid"
)

// AIService business interface
type AIService interface {
	ProcessChat(ctx context.Context, userID uuid.UUID, role string, req *model.AIChatRequest) (*model.AIChatResponse, error)
	CreateSession(ctx context.Context, userID uuid.UUID, title string, provider string, modelPref *string) (*model.AISession, error)
	DeleteSession(ctx context.Context, sessionID uuid.UUID, userID uuid.UUID) error
	ListSessions(ctx context.Context, userID uuid.UUID) ([]model.AISession, error)
	GetSessionMessages(ctx context.Context, sessionID uuid.UUID, userID uuid.UUID) ([]model.AIMessage, error)
	ApproveTool(ctx context.Context, approvalID uuid.UUID, userID uuid.UUID, role string) (*model.AIActionAuditLog, error)
	RejectTool(ctx context.Context, approvalID uuid.UUID, userID uuid.UUID, role string) (*model.AIActionAuditLog, error)
	GetUsage(ctx context.Context, userID uuid.UUID, role string) (*model.AIUsageStats, error)
	GenerateRCAForIncident(ctx context.Context, incidentID uuid.UUID) (*model.RCAResponse, error)
	ListModels(ctx context.Context) (map[string]interface{}, error)
}

// DefaultAIService implementation
type DefaultAIService struct {
	repo         repository.AIRepository
	incidentRepo repository.IncidentRepository
	client       integration.AIClient
	dockerSvc    DockerService
	k8sSvc       KubernetesService
	argoSvc      ArgoCDService
}

// NewDefaultAIService constructor
func NewDefaultAIService(
	repo repository.AIRepository,
	incidentRepo repository.IncidentRepository,
	client integration.AIClient,
	dockerSvc DockerService,
	k8sSvc KubernetesService,
	argoSvc ArgoCDService,
) *DefaultAIService {
	return &DefaultAIService{
		repo:         repo,
		incidentRepo: incidentRepo,
		client:       client,
		dockerSvc:    dockerSvc,
		k8sSvc:       k8sSvc,
		argoSvc:      argoSvc,
	}
}

// ProcessChat handle chat exchange
func (s *DefaultAIService) ProcessChat(
	ctx context.Context,
	userID uuid.UUID,
	role string,
	req *model.AIChatRequest,
) (*model.AIChatResponse, error) {
	startedAt := time.Now()
	modelPref := req.ModelPreference
	if modelPref == nil && req.Model != nil && *req.Model != "" {
		modelPref = req.Model
	}

	// validate or create session
	var sessionID uuid.UUID
	if req.SessionID != nil && *req.SessionID != uuid.Nil {
		sess, err := s.repo.GetSession(ctx, *req.SessionID)
		if err != nil {
			return nil, err
		}
		if sess == nil {
			return nil, apperror.NewNotFound("session not found")
		}
		if sess.UserID != userID {
			return nil, apperror.NewForbidden("access to session denied")
		}
		sessionID = *req.SessionID
		_ = s.repo.UpdateSessionActivity(ctx, sessionID)
	} else {
		title := req.Message
		if len(title) > 36 {
			title = title[:36] + "..."
		}
		newSession := &model.AISession{
			UserID:          userID,
			Title:           title,
			Status:          "active",
			ModelPreference: modelPref,
		}
		if err := s.repo.CreateSession(ctx, newSession); err != nil {
			return nil, fmt.Errorf("create chat session: %w", err)
		}
		sessionID = newSession.ID
	}

	// load recent history
	prevMessages, err := s.repo.GetMessagesBySession(ctx, sessionID, 20)
	if err != nil {
		slog.Warn("failed loading chat history", "error", err)
	}

	historyList := make([]map[string]string, 0, len(prevMessages))
	for _, m := range prevMessages {
		historyList = append(historyList, map[string]string{
			"role":    m.Role,
			"content": m.Content,
		})
	}

	// record user message
	userMsg := &model.AIMessage{
		SessionID: sessionID,
		Role:      "user",
		Content:   req.Message,
	}
	_ = s.repo.CreateMessage(ctx, userMsg)

	// dispatch to ai service
	clientResp, err := s.client.ChatWithOptions(ctx, sessionID.String(), userID.String(), req.Message, role, historyList, req.Provider, modelPref)
	if err != nil {
		slog.Error("ai chat failure", "error", err)
		return nil, fmt.Errorf("ai service communication: %w", err)
	}

	// record initial usage tracking
	usage := &model.AIUsageTracking{
		UserID:           userID,
		SessionID:        &sessionID,
		ModelProvider:    clientResp.ProviderName,
		ModelName:        clientResp.ModelUsed,
		InputTokens:      clientResp.InputTokens,
		OutputTokens:     clientResp.OutputTokens,
		EstimatedCostUSD: clientResp.EstimatedCostUSD,
	}
	_ = s.repo.RecordUsage(ctx, usage)

	// process tool calls
	parsedTools := make([]model.AIToolCall, 0, len(clientResp.ToolCalls))
	readOnlyOutputs := make([]string, 0)
	inputHash := sha256Hex(req.Message)

	for _, tcRaw := range clientResp.ToolCalls {
		name, _ := tcRaw["name"].(string)
		params, _ := tcRaw["parameters"].(map[string]interface{})
		reqApproval, _ := tcRaw["requires_approval"].(bool)
		reqRole, _ := tcRaw["required_role"].(string)

		tc := model.AIToolCall{
			ID:               uuid.New().String(),
			Name:             name,
			Parameters:       params,
			RequiresApproval: reqApproval,
			RequiredRole:     reqRole,
			Status:           "pending",
		}

		paramsBytes, _ := json.Marshal(params)

		if reqApproval {
			// create pending approval audit
			approvalID := uuid.New()
			tc.ApprovalID = &approvalID
			tc.Status = "requires_approval"

			audit := &model.AIActionAuditLog{
				ID:              approvalID,
				UserID:          userID,
				SessionID:       &sessionID,
				PromptInputHash: inputHash,
				ToolName:        &name,
				ToolParameters:  paramsBytes,
				ApprovalStatus:  "pending",
				ModelUsed:       &clientResp.ModelUsed,
			}
			_ = s.repo.CreateActionAudit(ctx, audit)
		} else {
			// execute read-only immediately
			execResult := s.executeReadOnlyTool(ctx, name, params)
			tc.Status = "executed"
			tc.Result = execResult
			readOnlyOutputs = append(readOnlyOutputs, fmt.Sprintf("[%s]: %s", name, execResult))

			// record executed audit
			audit := &model.AIActionAuditLog{
				UserID:          userID,
				SessionID:       &sessionID,
				PromptInputHash: inputHash,
				ToolName:        &name,
				ToolParameters:  paramsBytes,
				ApprovalStatus:  "auto_executed",
				ExecutionResult: &execResult,
				ModelUsed:       &clientResp.ModelUsed,
			}
			_ = s.repo.CreateActionAudit(ctx, audit)
		}

		parsedTools = append(parsedTools, tc)
	}

	finalContent := clientResp.Content
	finalModel := clientResp.ModelUsed
	finalProvider := clientResp.ProviderName
	totalInputTokens := clientResp.InputTokens
	totalOutputTokens := clientResp.OutputTokens
	totalCostUSD := clientResp.EstimatedCostUSD

	// If real cluster/container services produced read-only tool outputs, feed them back to LLM for grounded answer.
	if len(readOnlyOutputs) > 0 && (s.k8sSvc != nil || s.dockerSvc != nil || s.argoSvc != nil) {
		synthPrompt := fmt.Sprintf(
			"Based on the original request %q and these live infrastructure tool results below, provide a clear, accurate answer without inventing extra numbers or triggering additional tool calls:\n\n%s",
			req.Message,
			strings.Join(readOnlyOutputs, "\n\n"),
		)
		synthHistory := append(historyList, map[string]string{
			"role":    "assistant",
			"content": clientResp.Content,
		})
		if synthResp, sErr := s.client.ChatWithOptions(
			ctx,
			sessionID.String(),
			userID.String(),
			synthPrompt,
			role,
			synthHistory,
			req.Provider,
			modelPref,
		); sErr == nil && synthResp != nil && strings.TrimSpace(synthResp.Content) != "" {
			finalContent = synthResp.Content
			if synthResp.ModelUsed != "" {
				finalModel = synthResp.ModelUsed
			}
			if synthResp.ProviderName != "" {
				finalProvider = synthResp.ProviderName
			}
			totalInputTokens += synthResp.InputTokens
			totalOutputTokens += synthResp.OutputTokens
			totalCostUSD += synthResp.EstimatedCostUSD
			_ = s.repo.RecordUsage(ctx, &model.AIUsageTracking{
				UserID:           userID,
				SessionID:        &sessionID,
				ModelProvider:    synthResp.ProviderName,
				ModelName:        synthResp.ModelUsed,
				InputTokens:      synthResp.InputTokens,
				OutputTokens:     synthResp.OutputTokens,
				EstimatedCostUSD: synthResp.EstimatedCostUSD,
			})
		}
	}

	// record final assistant message
	asstMsg := &model.AIMessage{
		SessionID:    sessionID,
		Role:         "assistant",
		Content:      finalContent,
		ModelUsed:    &finalModel,
		InputTokens:  totalInputTokens,
		OutputTokens: totalOutputTokens,
	}
	_ = s.repo.CreateMessage(ctx, asstMsg)

	return &model.AIChatResponse{
		SessionID:        sessionID,
		MessageID:        asstMsg.ID,
		Role:             "assistant",
		Content:          finalContent,
		Reply:            finalContent,
		Provider:         finalProvider,
		Model:            finalModel,
		ModelUsed:        finalModel,
		ProviderName:     finalProvider,
		InputTokens:      totalInputTokens,
		OutputTokens:     totalOutputTokens,
		EstimatedCostUSD: totalCostUSD,
		CostUSD:          totalCostUSD,
		LatencyMs:        int(time.Since(startedAt).Milliseconds()),
		ToolCalls:        parsedTools,
		SecurityFlag:     clientResp.SecurityFlag,
	}, nil
}

// CreateSession new chat session
func (s *DefaultAIService) CreateSession(
	ctx context.Context,
	userID uuid.UUID,
	title string,
	provider string,
	modelPref *string,
) (*model.AISession, error) {
	// sanitize session title
	if title == "" {
		title = "New Conversation"
	}
	session := &model.AISession{
		UserID:          userID,
		Title:           title,
		Status:          "active",
		ModelPreference: modelPref,
	}
	if err := s.repo.CreateSession(ctx, session); err != nil {
		return nil, fmt.Errorf("create ai session: %w", err)
	}
	return session, nil
}

// DeleteSession remove chat session
func (s *DefaultAIService) DeleteSession(
	ctx context.Context,
	sessionID uuid.UUID,
	userID uuid.UUID,
) error {
	// delete session repository
	return s.repo.DeleteSession(ctx, sessionID, userID)
}

// ListSessions list user sessions
func (s *DefaultAIService) ListSessions(ctx context.Context, userID uuid.UUID) ([]model.AISession, error) {
	// query user sessions
	return s.repo.ListSessionsByUser(ctx, userID)
}

// GetSessionMessages get message history
func (s *DefaultAIService) GetSessionMessages(ctx context.Context, sessionID uuid.UUID, userID uuid.UUID) ([]model.AIMessage, error) {
	// verify session exists
	sess, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if sess.UserID != userID {
		return nil, apperror.NewForbidden("access to session denied")
	}
	return s.repo.GetMessagesBySession(ctx, sessionID, 50)
}

// ApproveTool handle approval execution
func (s *DefaultAIService) ApproveTool(ctx context.Context, approvalID uuid.UUID, userID uuid.UUID, role string) (*model.AIActionAuditLog, error) {
	// check audit record
	audit, err := s.repo.GetActionAudit(ctx, approvalID)
	if err != nil {
		return nil, err
	}

	if audit.ApprovalStatus != "pending" {
		return nil, apperror.NewBadRequest(fmt.Sprintf("action is not pending (status: %s)", audit.ApprovalStatus))
	}

	toolName := ""
	if audit.ToolName != nil {
		toolName = *audit.ToolName
	}

	// role check
	if toolName == "stop_container" && role != "admin" {
		return nil, apperror.NewForbidden("admin role required to stop containers")
	}
	if role != "admin" && role != "devops" {
		return nil, apperror.NewForbidden("devops or admin role required for write tools")
	}

	// execute mutating tool
	var params map[string]interface{}
	_ = json.Unmarshal(audit.ToolParameters, &params)
	result, execErr := s.executeWriteTool(ctx, toolName, params, userID.String(), "internal-ai-agent")
	if execErr != nil {
		errMsg := execErr.Error()
		audit.ApprovalStatus = "failed"
		audit.ExecutionResult = &errMsg
		_ = s.repo.UpdateActionAuditStatus(ctx, approvalID, "failed", &errMsg)
		return nil, fmt.Errorf("execute tool %s: %w", toolName, execErr)
	}

	audit.ApprovalStatus = "approved"
	audit.ExecutionResult = &result

	err = s.repo.UpdateActionAuditStatus(ctx, approvalID, "approved", &result)
	if err != nil {
		return nil, fmt.Errorf("update approval status: %w", err)
	}
	return audit, nil
}

// RejectTool handle tool rejection
func (s *DefaultAIService) RejectTool(ctx context.Context, approvalID uuid.UUID, userID uuid.UUID, role string) (*model.AIActionAuditLog, error) {
	// fetch audit record
	audit, err := s.repo.GetActionAudit(ctx, approvalID)
	if err != nil {
		return nil, err
	}

	if audit.ApprovalStatus != "pending" {
		return nil, apperror.NewBadRequest(fmt.Sprintf("action is not pending (status: %s)", audit.ApprovalStatus))
	}

	if audit.UserID != userID && role != "admin" {
		return nil, apperror.NewForbidden("not authorized to reject another user's pending action")
	}

	msg := "Action rejected by user"
	audit.ApprovalStatus = "rejected"
	audit.ExecutionResult = &msg

	err = s.repo.UpdateActionAuditStatus(ctx, approvalID, "rejected", &msg)
	if err != nil {
		return nil, fmt.Errorf("update rejection status: %w", err)
	}
	return audit, nil
}

// GetUsage get tracking metrics
func (s *DefaultAIService) GetUsage(ctx context.Context, userID uuid.UUID, role string) (*model.AIUsageStats, error) {
	// viewers see own usage, admins see global
	var filterID *uuid.UUID
	if role != "admin" {
		filterID = &userID
	}
	return s.repo.GetUsageStats(ctx, filterID)
}

// GenerateRCAForIncident diagnose incident
func (s *DefaultAIService) GenerateRCAForIncident(ctx context.Context, incidentID uuid.UUID) (*model.RCAResponse, error) {
	// fetch incident record
	inc, err := s.incidentRepo.GetByID(ctx, incidentID.String())
	if err != nil {
		return nil, fmt.Errorf("find incident: %w", err)
	}
	if inc == nil {
		return nil, apperror.NewNotFound("incident not found")
	}

	alertName := inc.AlertName
	if alertName == "" {
		alertName = inc.Title
	}

	namespace := inc.Namespace
	if namespace == "" {
		namespace = "default"
	}

	resource := inc.ResourceID
	if resource == "" {
		resource = inc.ResourceType
	}

	diagResp, err := s.client.Diagnose(
		ctx,
		incidentID.String(),
		alertName,
		inc.Severity,
		resource,
		namespace,
		inc.Description,
		map[string]interface{}{"status": inc.Status, "created_at": inc.CreatedAt},
	)
	if err != nil {
		return nil, fmt.Errorf("generate rca from ai client: %w", err)
	}

	// persist rca in database
	err = s.repo.UpdateIncidentRCA(ctx, incidentID, diagResp.RCASummary)
	if err != nil {
		slog.Error("failed persisting incident rca", "error", err)
	}

	generatedAt := diagResp.GeneratedAt
	if generatedAt == "" {
		generatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	return &model.RCAResponse{
		IncidentID:         incidentID,
		RCASummary:         diagResp.RCASummary,
		RootCause:          diagResp.RootCause,
		ImpactAnalysis:     diagResp.ImpactAnalysis,
		RecommendedActions: diagResp.RecommendedActions,
		PreventionSteps:    diagResp.PreventionSteps,
		ConfidenceScore:    diagResp.ConfidenceScore,
		GeneratedAt:        generatedAt,
		ModelUsed:          diagResp.ModelUsed,
		ProviderName:       diagResp.ProviderName,
		EstimatedCostUSD:   diagResp.EstimatedCostUSD,
	}, nil
}

func formatCompactJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	s := string(b)
	const maxLen = 3000
	if len(s) > maxLen {
		return s[:maxLen] + "...(truncated)"
	}
	return s
}

// executeReadOnlyTool run read tool
func (s *DefaultAIService) executeReadOnlyTool(ctx context.Context, name string, params map[string]interface{}) string {
	switch name {
	case "get_pod_status":
		ns, _ := params["namespace"].(string)
		queryNS := ns
		if queryNS == "" {
			queryNS = "default"
		}
		if strings.EqualFold(queryNS, "all") {
			queryNS = ""
		}
		if s.k8sSvc == nil {
			return fmt.Sprintf("Error: Kubernetes service is unavailable for namespace '%s'", ns)
		}
		if podName, _ := params["pod_name"].(string); podName != "" {
			if queryNS == "" {
				queryNS = "default"
			}
			pod, err := s.k8sSvc.GetPod(ctx, queryNS, podName)
			if err != nil {
				return fmt.Sprintf("Error getting pod '%s/%s': %v", queryNS, podName, err)
			}
			return formatCompactJSON(pod)
		}
		pods, err := s.k8sSvc.ListPods(ctx, queryNS)
		if err != nil {
			return fmt.Sprintf("Error listing pods in namespace '%s': %v", ns, err)
		}
		return formatCompactJSON(map[string]interface{}{
			"namespace": queryNS,
			"total":     len(pods),
			"pods":      pods,
		})

	case "get_deployment_info":
		ns, _ := params["namespace"].(string)
		if ns == "" {
			ns = "default"
		}
		dep, _ := params["deployment_name"].(string)
		if s.k8sSvc == nil {
			return fmt.Sprintf("Error: Kubernetes service is unavailable for deployment '%s/%s'", ns, dep)
		}
		if dep != "" {
			info, err := s.k8sSvc.GetDeployment(ctx, ns, dep)
			if err != nil {
				return fmt.Sprintf("Error getting deployment '%s/%s': %v", ns, dep, err)
			}
			return formatCompactJSON(info)
		}
		deps, err := s.k8sSvc.ListDeployments(ctx, ns)
		if err != nil {
			return fmt.Sprintf("Error listing deployments in '%s': %v", ns, err)
		}
		return formatCompactJSON(deps)

	case "get_node_resources":
		if s.k8sSvc == nil {
			return "Error: Kubernetes service is unavailable"
		}
		nodes, err := s.k8sSvc.ListNodes(ctx)
		if err != nil {
			return fmt.Sprintf("Error listing nodes: %v", err)
		}
		if targetNode, _ := params["node_name"].(string); targetNode != "" {
			filtered := make([]model.NodeSummary, 0, 1)
			for _, n := range nodes {
				if n.Name == targetNode {
					filtered = append(filtered, n)
				}
			}
			return formatCompactJSON(filtered)
		}
		return formatCompactJSON(nodes)

	case "get_container_logs":
		cid, _ := params["container_id"].(string)
		tailF, ok := params["tail_lines"].(float64)
		tail := 100
		if ok && tailF > 0 {
			tail = int(tailF)
		}
		if s.dockerSvc == nil {
			return fmt.Sprintf("Error: Docker service is unavailable for container '%s'", cid)
		}
		if cid == "" {
			return "Error: container_id parameter is required"
		}
		logs, err := s.dockerSvc.GetContainerLogs(ctx, cid, tail)
		if err != nil {
			return fmt.Sprintf("Error fetching logs for '%s': %v", cid, err)
		}
		if len(logs) > 4000 {
			return logs[len(logs)-4000:]
		}
		return logs

	case "list_docker_containers":
		if s.dockerSvc == nil {
			return "Error: Docker service is unavailable"
		}
		filter, _ := params["status_filter"].(string)
		if filter == "" {
			filter = "all"
		}
		containers, err := s.dockerSvc.ListContainers(ctx, filter)
		if err != nil {
			return fmt.Sprintf("Error listing Docker containers: %v", err)
		}
		return formatCompactJSON(map[string]interface{}{
			"filter":     filter,
			"total":      len(containers),
			"containers": containers,
		})

	case "get_docker_stats":
		cid, _ := params["container_id"].(string)
		if s.dockerSvc == nil {
			return fmt.Sprintf("Error: Docker service is unavailable for container '%s'", cid)
		}
		if cid == "" {
			return "Error: container_id parameter is required"
		}
		stats, err := s.dockerSvc.GetContainerStats(ctx, cid)
		if err != nil {
			return fmt.Sprintf("Error fetching stats for container '%s': %v", cid, err)
		}
		return formatCompactJSON(stats)

	case "get_argocd_app_status":
		app, _ := params["app_name"].(string)
		if s.argoSvc == nil {
			return fmt.Sprintf("Error: ArgoCD service is unavailable for application '%s'", app)
		}
		if app == "" {
			apps, err := s.argoSvc.ListApplications(ctx, "argocd")
			if err != nil {
				return fmt.Sprintf("Error listing ArgoCD applications: %v", err)
			}
			return formatCompactJSON(apps)
		}
		detail, err := s.argoSvc.GetApplication(ctx, "argocd", app)
		if err != nil {
			return fmt.Sprintf("Error inspecting ArgoCD application '%s': %v", app, err)
		}
		return formatCompactJSON(detail.ArgoApplicationSummary)

	case "get_argocd_history":
		app, _ := params["app_name"].(string)
		if s.argoSvc == nil {
			return fmt.Sprintf("Error: ArgoCD service is unavailable for application '%s'", app)
		}
		if app == "" {
			return "Error: app_name parameter is required"
		}
		detail, err := s.argoSvc.GetApplication(ctx, "argocd", app)
		if err != nil {
			return fmt.Sprintf("Error fetching ArgoCD history for '%s': %v", app, err)
		}
		limit := 10
		if lf, ok := params["limit"].(float64); ok && lf > 0 {
			limit = int(lf)
		}
		history := detail.History
		if len(history) > limit {
			history = history[:limit]
		}
		return formatCompactJSON(map[string]interface{}{
			"app_name": app,
			"history":  history,
		})

	default:
		return fmt.Sprintf("Unsupported read-only tool '%s'", name)
	}
}

// executeWriteTool run write tool and propagate real execution errors.
func (s *DefaultAIService) executeWriteTool(ctx context.Context, name string, params map[string]interface{}, actor string, ip string) (string, error) {
	switch name {
	case "restart_deployment":
		ns, _ := params["namespace"].(string)
		dep, _ := params["deployment_name"].(string)
		if ns == "" {
			ns = "default"
		}
		if dep == "" {
			return "", fmt.Errorf("deployment_name parameter is required")
		}
		if s.k8sSvc == nil {
			return "", fmt.Errorf("kubernetes service is unavailable")
		}
		if err := s.k8sSvc.RestartDeployment(ctx, ns, dep, actor, ip); err != nil {
			return "", err
		}
		return fmt.Sprintf("Rolling restart triggered for deployment '%s/%s'", ns, dep), nil

	case "scale_deployment":
		ns, _ := params["namespace"].(string)
		dep, _ := params["deployment_name"].(string)
		replicas, _ := params["replicas"].(float64)
		if ns == "" {
			ns = "default"
		}
		if dep == "" {
			return "", fmt.Errorf("deployment_name parameter is required")
		}
		if s.k8sSvc == nil {
			return "", fmt.Errorf("kubernetes service is unavailable")
		}
		if err := s.k8sSvc.ScaleDeployment(ctx, ns, dep, int32(replicas), actor, ip); err != nil {
			return "", err
		}
		return fmt.Sprintf("Deployment '%s/%s' scaled to %d replicas", ns, dep, int(replicas)), nil

	case "restart_container":
		cid, _ := params["container_id"].(string)
		if cid == "" {
			return "", fmt.Errorf("container_id parameter is required")
		}
		if s.dockerSvc == nil {
			return "", fmt.Errorf("docker service is unavailable")
		}
		if err := s.dockerSvc.RestartContainer(ctx, cid, actor, ip); err != nil {
			return "", err
		}
		return fmt.Sprintf("Container '%s' restarted successfully", cid), nil

	case "stop_container":
		cid, _ := params["container_id"].(string)
		if cid == "" {
			return "", fmt.Errorf("container_id parameter is required")
		}
		if s.dockerSvc == nil {
			return "", fmt.Errorf("docker service is unavailable")
		}
		if err := s.dockerSvc.StopContainer(ctx, cid, actor, ip); err != nil {
			return "", err
		}
		return fmt.Sprintf("Container '%s' stopped successfully", cid), nil

	case "sync_argocd_app":
		app, _ := params["app_name"].(string)
		prune, _ := params["prune"].(bool)
		if app == "" {
			return "", fmt.Errorf("app_name parameter is required")
		}
		if s.argoSvc == nil {
			return "", fmt.Errorf("argocd service is unavailable")
		}
		if err := s.argoSvc.SyncApplication(ctx, "argocd", app, model.ArgoSyncRequest{Prune: prune}, actor, ip); err != nil {
			return "", err
		}
		return fmt.Sprintf("ArgoCD application '%s' synchronization triggered (prune=%v)", app, prune), nil

	default:
		return "", fmt.Errorf("unsupported write action '%s'", name)
	}
}

func (s *DefaultAIService) ListModels(ctx context.Context) (map[string]interface{}, error) {
	// fetch models from ai client
	if s.client == nil {
		return map[string]interface{}{"data": []interface{}{}}, nil
	}
	return s.client.GetModels(ctx)
}

func sha256Hex(text string) string {
	// compute input hash
	h := sha256.Sum256([]byte(strings.TrimSpace(text)))
	return hex.EncodeToString(h[:])
}
