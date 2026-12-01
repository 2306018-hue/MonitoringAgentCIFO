"use client";

import * as React from "react";
import { Server, Activity, GitBranch, Cpu, CheckCircle2, ShieldAlert } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { Badge } from "../ui/badge";
import { dockerService } from "../../services/docker-service";
import { argocdService } from "../../services/argocd-service";
import { aiService } from "../../services/ai-service";

export function ArchitectureStatus() {
  // 1. Docker Daemon live telemetry
  const { data: stats } = useQuery({
    queryKey: ["monitoring", "dashboard-stats"],
    queryFn: () => dockerService.getDashboardStats(),
    refetchInterval: 15000,
  });

  const { data: imagesData } = useQuery({
    queryKey: ["docker", "images"],
    queryFn: () => dockerService.getImages(),
    refetchInterval: 30000,
  });

  // 2. ArgoCD GitOps live status
  const { data: argoOverview } = useQuery({
    queryKey: ["argocd", "overview"],
    queryFn: () => argocdService.getOverview(),
    refetchInterval: 15000,
  });

  // 3. AI Usage, Models, & Real Health Telemetry
  const { data: aiUsage } = useQuery({
    queryKey: ["ai", "usage-stats"],
    queryFn: () => aiService.getUsageStats(),
    refetchInterval: 15000,
  });

  const { data: aiModels } = useQuery({
    queryKey: ["ai", "models"],
    queryFn: () => aiService.getModels(),
    refetchInterval: 30000,
  });

  const { data: sysHealth } = useQuery({
    queryKey: ["monitoring", "health"],
    queryFn: () => dockerService.getSystemHealth(),
    refetchInterval: 15000,
  });

  const checks = sysHealth?.checks || {};
  const vmStatus = checks.victoriametrics || "unknown";
  const dockerStatus = checks.docker || (stats ? "connected" : "unknown");
  const k8sStatus = checks.kubernetes || "unknown";
  const argoStatus = checks.argocd || (argoOverview ? "connected" : "unknown");
  const aiStatus = checks.ai_service || (aiModels && aiModels.length > 0 ? "connected" : "unknown");

  const hasIncidents = (stats?.active_incidents ?? 0) > 0;
  const isOutOfSync = (argoOverview?.out_of_sync ?? 0) > 0;
  const isDegraded =
    dockerStatus !== "connected" ||
    aiStatus !== "connected";
  const containerCount = stats?.total_containers ?? 0;
  const runningCount = stats?.containers_on ?? 0;
  const imageCount = imagesData?.data?.length ?? 0;
  const defaultModelInfo = aiModels?.find((m) => m.is_default) || aiModels?.[0];
  const activeModel = aiUsage?.active_model || defaultModelInfo?.model_name || "Uninitialized";

  return (
    <div className="bg-[var(--bg-card)] border border-[var(--border-default)] rounded-xl p-5 shadow-sm flex flex-col h-[320px]">
      {/* Header */}
      <div className="flex items-center justify-between pb-3 border-b border-[var(--border-subtle)]">
        <div className="flex items-center gap-2.5 text-left">
          <div className="p-2 rounded-lg bg-pink-500/10 border border-pink-500/30 text-[var(--accent-pink)]">
            <Server className="w-4 h-4" />
          </div>
          <div>
            <h3 className="text-sm font-bold text-[var(--text-primary)]">
              Agent Architecture &amp; Sub-systems
            </h3>
            <span className="text-[11px] font-mono text-[var(--text-muted)]">
              Live Microservice Telemetry &amp; AI Engine Status
            </span>
          </div>
        </div>

        <Badge
          variant={hasIncidents || isOutOfSync || isDegraded ? "warning" : "cyan"}
          size="sm"
          pulse={hasIncidents || isOutOfSync || isDegraded}
        >
          {hasIncidents
            ? `${stats?.active_incidents} Active Alerts`
            : isOutOfSync
            ? "Sync Drift Detected"
            : isDegraded
            ? "Subsystem Degraded"
            : "System Nominal"}
        </Badge>
      </div>

      {/* Grid of Microservice Engines */}
      <div className="grid grid-cols-2 gap-3 py-3 flex-1">
        {/* Prober & Telemetry Engine */}
        <div className="p-3 rounded-lg bg-[var(--bg-secondary)]/70 border border-[var(--border-subtle)] flex flex-col justify-between text-left">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Activity className="w-4 h-4 text-emerald-400" />
              <span className="text-xs font-bold text-[var(--text-primary)]">
                Telemetry &amp; K8s
              </span>
            </div>
            <span
              className={`text-[10px] font-mono px-1.5 py-0.5 rounded border ${
                vmStatus === "connected"
                  ? "bg-emerald-500/10 text-emerald-400 border-emerald-500/20"
                  : "bg-amber-500/10 text-amber-400 border-amber-500/20"
              }`}
            >
              {vmStatus === "connected" ? "TSDB Live" : "Host Probe"}
            </span>
          </div>
          <div className="mt-2 text-[11px] text-[var(--text-secondary)] font-mono">
            VictoriaMetrics: {vmStatus} &bull; Kubernetes: {k8sStatus}
          </div>
          <div
            className={`mt-2 flex items-center gap-1.5 text-[10px] font-mono ${
              vmStatus === "connected" && k8sStatus === "connected"
                ? "text-emerald-400"
                : "text-amber-400"
            }`}
          >
            {vmStatus === "connected" || k8sStatus === "connected" ? (
              <CheckCircle2 className="w-3 h-3" />
            ) : (
              <ShieldAlert className="w-3 h-3" />
            )}
            <span>DB: {checks.database || "checking"} &bull; Redis: {checks.redis || "checking"}</span>
          </div>
        </div>

        {/* Docker Daemon */}
        <div className="p-3 rounded-lg bg-[var(--bg-secondary)]/70 border border-[var(--border-subtle)] flex flex-col justify-between text-left">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Server className="w-4 h-4 text-cyan-400" />
              <span className="text-xs font-bold text-[var(--text-primary)]">
                Docker Daemon
              </span>
            </div>
            <span
              className={`text-[10px] font-mono px-1.5 py-0.5 rounded border ${
                dockerStatus === "connected"
                  ? "bg-cyan-500/10 text-cyan-400 border-cyan-500/20"
                  : "bg-rose-500/10 text-rose-400 border-rose-500/20"
              }`}
            >
              {dockerStatus === "connected" ? "Connected" : dockerStatus}
            </span>
          </div>
          <div className="mt-2 text-[11px] text-[var(--text-secondary)] font-mono">
            {runningCount} of {containerCount} containers running &bull; {imageCount} cached images.
          </div>
          <div
            className={`mt-2 flex items-center gap-1.5 text-[10px] font-mono ${
              dockerStatus === "connected" ? "text-cyan-400" : "text-rose-400"
            }`}
          >
            {dockerStatus === "connected" ? (
              <CheckCircle2 className="w-3 h-3" />
            ) : (
              <ShieldAlert className="w-3 h-3" />
            )}
            <span>Socket: {dockerStatus} &bull; Redis: {checks.redis || "unknown"}</span>
          </div>
        </div>

        {/* ArgoCD Sync */}
        <div className="p-3 rounded-lg bg-[var(--bg-secondary)]/70 border border-[var(--border-subtle)] flex flex-col justify-between text-left">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <GitBranch className="w-4 h-4 text-amber-400" />
              <span className="text-xs font-bold text-[var(--text-primary)]">
                ArgoCD Controller
              </span>
            </div>
            <span
              className={`text-[10px] font-mono px-1.5 py-0.5 rounded border ${
                argoStatus === "connected"
                  ? "bg-amber-500/10 text-amber-400 border-amber-500/20"
                  : "bg-slate-500/10 text-slate-400 border-slate-500/20"
              }`}
            >
              {argoStatus === "connected" ? "GitOps" : argoStatus}
            </span>
          </div>
          <div className="mt-2 text-[11px] text-[var(--text-secondary)] font-mono">
            {argoOverview?.synced ?? 0} of {argoOverview?.total ?? 0} applications synchronized with Git repository.
          </div>
          <div className="mt-2 flex items-center gap-1.5 text-[10px] font-mono text-amber-400">
            {argoStatus !== "connected" ? (
              <>
                <ShieldAlert className="w-3 h-3 text-slate-400" />
                <span className="text-slate-400">Controller: {argoStatus}</span>
              </>
            ) : isOutOfSync ? (
              <>
                <ShieldAlert className="w-3 h-3 text-amber-400" />
                <span>{argoOverview?.out_of_sync} Drifts &bull; Manual Sync Available</span>
              </>
            ) : (
              <>
                <CheckCircle2 className="w-3 h-3 text-emerald-400" />
                <span className="text-emerald-400">
                  {(argoOverview?.total ?? 0) > 0 ? "All Synced • Zero Configuration Drift" : "No Managed Applications"}
                </span>
              </>
            )}
          </div>
        </div>

        {/* Model AI Engine */}
        <div className="p-3 rounded-lg bg-[var(--bg-secondary)]/70 border border-[var(--border-subtle)] flex flex-col justify-between text-left">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Cpu className="w-4 h-4 text-[var(--accent-pink)]" />
              <span className="text-xs font-bold text-[var(--text-primary)] truncate max-w-[110px]" title={activeModel}>
                {activeModel}
              </span>
            </div>
            <span
              className={`text-[10px] font-mono px-1.5 py-0.5 rounded border ${
                aiStatus === "connected"
                  ? "bg-pink-500/10 text-[var(--accent-pink)] border-pink-500/20"
                  : "bg-rose-500/10 text-rose-400 border-rose-500/20"
              }`}
            >
              {aiStatus === "connected" ? "Online" : aiStatus}
            </span>
          </div>
          <div className="mt-2 text-[11px] text-[var(--text-secondary)] font-mono">
            {aiUsage?.total_calls ?? aiUsage?.request_count ?? 0} Inferences &bull; Prompt: {aiUsage?.prompt_tokens ?? 0} Tok
          </div>
          <div
            className={`mt-2 flex items-center gap-1.5 text-[10px] font-mono ${
              aiStatus === "connected" ? "text-[var(--accent-pink)]" : "text-rose-400"
            }`}
          >
            {aiStatus === "connected" ? (
              <CheckCircle2 className="w-3 h-3" />
            ) : (
              <ShieldAlert className="w-3 h-3" />
            )}
            <span>
              {aiStatus === "connected"
                ? `${aiModels?.length ?? 1} Models Registered`
                : `AI Service: ${aiStatus}`}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}
