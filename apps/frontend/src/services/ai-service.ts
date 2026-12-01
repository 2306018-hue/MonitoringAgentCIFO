import { apiClient } from "../lib/api-client";
import {
  ModelInfo,
  AISession,
  AIMessage,
  AIChatRequest,
  AIChatResponse,
  ToolApprovalRequest,
  AIUsageStats,
  RCAResponse,
} from "../types/ai";

export const aiService = {
  // getModels fetches available AI providers and models with guaranteed normalization
  async getModels(): Promise<ModelInfo[]> {
    try {
      const res = await apiClient.get("/api/v1/ai/models");
      const d = res.data;
      let rawList: any[] = [];
      if (Array.isArray(d)) rawList = d;
      else if (d?.data && Array.isArray(d.data)) rawList = d.data;
      else if (d?.models && Array.isArray(d.models)) rawList = d.models;
      else if (d?.providers && Array.isArray(d.providers)) rawList = d.providers;

      if (!rawList || rawList.length === 0) {
        return [
          {
            id: "gemini-2.0-flash",
            provider: "google",
            model_name: "Gemini 2.0 Flash",
            is_default: true,
            status: "available",
          },
          {
            id: "gpt-4o-mini",
            provider: "openai",
            model_name: "GPT-4o Mini",
            is_default: false,
            status: "available",
          },
          {
            id: "claude-3-5-sonnet-20241022",
            provider: "anthropic",
            model_name: "Claude 3.5 Sonnet",
            is_default: false,
            status: "available",
          },
          {
            id: "llama3",
            provider: "ollama",
            model_name: "Llama 3 (Local)",
            is_default: false,
            status: "available",
          },
        ];
      }

      return rawList.map((item: any, idx: number) => {
        const provider = item.provider || item.name || "google";
        const modelName = item.model_name || item.model || item.id || "Gemini 2.0 Flash";
        const id = item.id || item.model || `${provider}-${idx}`;
        const isDefault =
          item.is_default !== undefined
            ? Boolean(item.is_default)
            : Boolean(item.name === d?.active_provider || idx === 0);
        const status = item.circuit_state === "open" ? "degraded" : (item.status || "available");

        const modelObj: ModelInfo = {
          id: String(id),
          provider: String(provider),
          model_name: String(modelName),
          is_default: isDefault,
          status: status,
        };

        if (item.context_window !== undefined) {
          modelObj.context_window = item.context_window;
        }
        if (item.input_cost_per_1k !== undefined) {
          modelObj.input_cost_per_1k = item.input_cost_per_1k;
        }

        return modelObj;
      });
    } catch {
      return [
        {
          id: "gemini-2.0-flash",
          provider: "google",
          model_name: "Gemini 2.0 Flash",
          is_default: true,
          status: "available",
        },
      ];
    }
  },

  // listSessions fetches user AI chat sessions
  async listSessions(): Promise<AISession[]> {
    const res = await apiClient.get("/api/v1/ai/sessions");
    const d = res.data;
    let rawList: any[] = [];
    if (Array.isArray(d)) rawList = d;
    else if (d?.sessions && Array.isArray(d.sessions)) rawList = d.sessions;
    else if (d?.data && Array.isArray(d.data)) rawList = d.data;

    return rawList.map((s: any) => {
      if (s.provider !== undefined && s.model !== undefined && s.updated_at !== undefined) {
        return s as AISession;
      }
      return {
        ...s,
        provider: s.provider ?? "google",
        model: s.model ?? s.model_preference ?? "gemini-2.0-flash",
        updated_at: s.updated_at ?? s.last_activity_at ?? s.created_at ?? "",
      };
    });
  },

  // createSession creates a new chat session
  async createSession(title?: string, provider?: string, model?: string): Promise<AISession> {
    const res = await apiClient.post("/api/v1/ai/sessions", { title, provider, model });
    const s = res.data?.data || res.data;
    if (!s || (s.provider !== undefined && s.model !== undefined && s.updated_at !== undefined)) {
      return s;
    }
    return {
      ...s,
      provider: s.provider ?? provider ?? "google",
      model: s.model ?? s.model_preference ?? model ?? "gemini-2.0-flash",
      updated_at: s.updated_at ?? s.last_activity_at ?? s.created_at ?? "",
    };
  },

  // deleteSession removes a chat session
  async deleteSession(sessionId: string): Promise<void> {
    await apiClient.delete(`/api/v1/ai/sessions/${sessionId}`);
  },

  // getSessionMessages retrieves history for a session
  async getSessionMessages(sessionId: string): Promise<AIMessage[]> {
    const res = await apiClient.get(`/api/v1/ai/sessions/${sessionId}/messages`);
    const d = res.data;
    if (Array.isArray(d)) return d;
    if (d?.messages && Array.isArray(d.messages)) return d.messages;
    if (d?.data && Array.isArray(d.data)) return d.data;
    return [];
  },

  // sendMessage sends a prompt to AI assistant
  async sendMessage(req: AIChatRequest): Promise<AIChatResponse> {
    const res = await apiClient.post("/api/v1/ai/chat", req);
    const raw = res.data?.data || res.data;
    if (
      raw &&
      raw.reply !== undefined &&
      raw.provider !== undefined &&
      raw.model !== undefined &&
      raw.cost_usd !== undefined &&
      raw.latency_ms !== undefined
    ) {
      return raw;
    }
    return {
      ...raw,
      reply: raw?.reply ?? raw?.content ?? "",
      provider: raw?.provider ?? raw?.provider_name ?? "google",
      model: raw?.model ?? raw?.model_used ?? "",
      latency_ms: raw?.latency_ms ?? 0,
      cost_usd: raw?.cost_usd ?? raw?.estimated_cost_usd ?? 0,
    };
  },

  // approveTool approves or rejects a pending write tool
  async approveTool(req: ToolApprovalRequest): Promise<{ status: string; message: string; result?: string }> {
    const action = req.approved ? "approve" : "reject";
    const res = await apiClient.post(`/api/v1/ai/tools/${req.tool_call_id}/${action}`, {
      session_id: req.session_id,
      approved: req.approved,
      reason: req.reason,
    });
    const raw = res.data?.data || res.data;
    if (raw && !raw.status && raw.approval_status) {
      const isApproved = raw.approval_status === "approved";
      return {
        status: isApproved ? "success" : raw.approval_status,
        message: raw.execution_result || (isApproved ? "Tool approved and executed" : "Action rejected by user"),
        result: raw.execution_result,
      };
    }
    return raw;
  },

  // getUsageStats retrieves AI token and cost metrics
  async getUsageStats(): Promise<AIUsageStats> {
    const res = await apiClient.get("/api/v1/ai/usage");
    const raw = res.data?.data || res.data;
    if (!raw) return raw;
    const modelBreakdown = raw.model_breakdown as Record<string, number> | undefined;
    let inferredModel = raw.active_model;
    if (!inferredModel && modelBreakdown) {
      const entries = Object.entries(modelBreakdown);
      if (entries.length > 0) {
        entries.sort((a, b) => b[1] - a[1]);
        inferredModel = entries[0][0];
      }
    }
    return {
      ...raw,
      total_calls: raw.total_calls ?? raw.request_count ?? 0,
      prompt_tokens: raw.prompt_tokens ?? 0,
      completion_tokens: raw.completion_tokens ?? 0,
      total_sessions: raw.total_sessions ?? 0,
      total_messages: raw.total_messages ?? 0,
      active_model: inferredModel,
    };
  },

  // generateIncidentRCA triggers AI root cause analysis for an incident
  async generateIncidentRCA(incidentId: string, model?: string): Promise<RCAResponse> {
    const res = await apiClient.post(`/api/v1/incidents/${incidentId}/rca`, { model });
    return res.data?.data || res.data;
  },
};

export default aiService;
