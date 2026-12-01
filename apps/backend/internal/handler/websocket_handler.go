package handler

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/cifo-monitoring/backend/internal/service"
	"github.com/cifo-monitoring/backend/internal/ws"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

// WebSocketHandler manages ws connections
type WebSocketHandler struct {
	hub            *ws.Hub
	authService    *service.AuthService
	logger         *slog.Logger
	allowedOrigins []string
	upgrader       websocket.Upgrader
}

// NewWebSocketHandler creates handler instance
func NewWebSocketHandler(hub *ws.Hub, authService *service.AuthService, logger *slog.Logger) *WebSocketHandler {
	h := &WebSocketHandler{
		hub:         hub,
		authService: authService,
		logger:      logger,
	}
	h.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     h.checkOrigin,
	}
	return h
}

// SetAllowedOrigins configures allowed WebSocket browser origins.
func (h *WebSocketHandler) SetAllowedOrigins(origins []string) {
	h.allowedOrigins = origins
}

func (h *WebSocketHandler) checkOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		// Allow non-browser / CLI WebSocket clients authenticated by JWT.
		return true
	}
	if len(h.allowedOrigins) == 0 {
		return strings.Contains(origin, "localhost") || strings.Contains(origin, "127.0.0.1")
	}
	for _, allowed := range h.allowedOrigins {
		if strings.EqualFold(strings.TrimRight(origin, "/"), strings.TrimRight(allowed, "/")) {
			return true
		}
	}
	return false
}

// HandleWebSocket upgrades and handles ws
func (h *WebSocketHandler) HandleWebSocket(c echo.Context) error {
	token := c.QueryParam("token")
	if token == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "missing authentication token")
	}

	claims, err := h.authService.ValidateToken(c.Request().Context(), token)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid authentication token")
	}

	conn, err := h.upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		h.logger.Warn("ws upgrade failed", slog.String("error", err.Error()))
		return err
	}

	userID := claims.Subject
	username := claims.PreferredUsername
	if username == "" {
		username = claims.Name
	}

	role := h.authService.ExtractRole(claims)
	client := ws.NewClient(h.hub, conn, userID, username, h.logger)
	client.SetRole(role)
	h.hub.Register(client)

	// start pumps
	go client.WritePump()
	client.ReadPump()

	return nil
}
