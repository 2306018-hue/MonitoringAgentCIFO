import json
import logging
import os
import re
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
    root_cause: str = ""
    impact_analysis: str = ""
    recommended_actions: list[str] = Field(default_factory=list)
    prevention_steps: list[str] = Field(default_factory=list)
    confidence_score: float = 0.8
    generated_at: str = ""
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

    # hydrate history if memory empty, sanitizing and filtering injected content
    if not memory.messages and req.history:
        for item in req.history:
            hist_content = PromptSanitizer.sanitize_input(item.get("content", ""))
            hist_injected, _ = PromptSanitizer.detect_injection(hist_content)
            if not hist_injected:
                memory.add_message(role=item.get("role", "user"), content=hist_content)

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


def _render_diagnosis_prompt(req: DiagnoseRequest) -> str:
    # Substitute placeholders literally so braces in alert names or logs cannot raise KeyError/ValueError.
    return (
        DIAGNOSIS_PROMPT.replace("{alert_name}", req.alert_name)
        .replace("{resource}", req.resource)
        .replace("{namespace}", req.namespace)
        .replace("{severity}", req.severity)
    )


def _extract_structured_rca(content: str) -> dict[str, Any]:
    # Extract markdown sections into structured fields with concise fallbacks.
    sections: dict[str, str] = {}
    current_heading = ""
    buffer: list[str] = []

    for line in content.splitlines():
        heading_match = re.match(r"^\s*#{1,4}\s+(.*)$", line)
        if heading_match:
            if current_heading:
                sections[current_heading] = "\n".join(buffer).strip()
            current_heading = heading_match.group(1).strip().lower()
            buffer = []
        else:
            buffer.append(line)
    if current_heading:
        sections[current_heading] = "\n".join(buffer).strip()

    def pick_section(keywords: tuple[str, ...]) -> str:
        for title, body in sections.items():
            if any(k in title for k in keywords) and body:
                return body
        return ""

    root_cause = pick_section(("root cause", "penyebab"))
    impact = pick_section(("impact", "dampak"))
    remediation_raw = pick_section(("remediation", "recommended", "mitigation", "action", "tindakan"))
    prevention_raw = pick_section(("prevention", "hardening", "permanent"))

    def extract_bullets(block: str) -> list[str]:
        items: list[str] = []
        for raw_line in block.splitlines():
            cleaned = re.sub(r"^\s*(?:[-*]|\d+\.)\s+", "", raw_line).strip()
            if cleaned:
                items.append(cleaned)
        return items

    recommended_actions = extract_bullets(remediation_raw)
    prevention_steps = extract_bullets(prevention_raw)

    if not prevention_steps:
        prevention_steps = [
            step for step in recommended_actions if "permanent" in step.lower() or "alert" in step.lower()
        ]
    if not root_cause:
        paragraphs = [p.strip() for p in content.split("\n\n") if p.strip()]
        root_cause = paragraphs[1] if len(paragraphs) > 1 else (paragraphs[0] if paragraphs else "")

    return {
        "root_cause": root_cause,
        "impact_analysis": impact,
        "recommended_actions": recommended_actions,
        "prevention_steps": prevention_steps,
        "confidence_score": 0.85 if root_cause else 0.7,
    }


@app.post("/api/v1/diagnose", response_model=DiagnoseResponse)
async def diagnose_endpoint(req: DiagnoseRequest) -> DiagnoseResponse:
    # generate automated rca
    tracer = get_tracer()
    trace_id, _ = get_current_trace_ids()
    logger.info("received rca diagnose request for incident %s (trace: %s)", req.incident_id, trace_id)

    prompt_text = _render_diagnosis_prompt(req)
    sanitized_logs = PromptSanitizer.sanitize_input(req.logs) if req.logs else ""
    if sanitized_logs:
        logs_injected, inj_type = PromptSanitizer.detect_injection(sanitized_logs)
        if logs_injected:
            logger.warning("stripped potential prompt injection in diagnose logs: %s", inj_type)
            sanitized_logs = "[Log snippet redacted by prompt security filter due to suspicious instruction pattern]"
    metrics_block = json.dumps(req.metrics, ensure_ascii=False) if req.metrics else "{}"

    full_query = (
        f"{prompt_text}\n\n"
        f"Recent Telemetry and Logs:\n{sanitized_logs if sanitized_logs else 'No raw logs attached.'}\n\n"
        f"Incident Metadata & Metrics:\n{metrics_block}"
    )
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

    structured = _extract_structured_rca(response.content)

    return DiagnoseResponse(
        incident_id=req.incident_id,
        rca_summary=response.content,
        root_cause=structured["root_cause"],
        impact_analysis=structured["impact_analysis"],
        recommended_actions=structured["recommended_actions"],
        prevention_steps=structured["prevention_steps"],
        confidence_score=structured["confidence_score"],
        generated_at=datetime.now(timezone.utc).isoformat(),
        model_used=response.model_used,
        provider_name=response.provider_name,
        input_tokens=response.input_tokens,
        output_tokens=response.output_tokens,
        estimated_cost_usd=response.estimated_cost_usd,
    )
