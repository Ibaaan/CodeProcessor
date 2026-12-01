package server

import (
	"codeproccessor/domain"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encoding response", "error", err)
	}
}

func writeInternalError(w http.ResponseWriter, message string, err error) {
	slog.Error("INTERNAL ERROR", "msg", message, "err", err)
	writeJSON(w, 500, message)
}

func extractUserId(ctx context.Context, w http.ResponseWriter) (uint64, bool) {
	sess, ok := ctx.Value(domain.SessionKey).(*domain.Session)
	if !ok || sess == nil {
		writeInternalError(w, "could not retrieve session", nil)
		return 0, true
	}

	userId, ok := sess.Get(domain.UserIdKey).(uint64)
	if !ok {
		writeInternalError(w, "could not retrieve authenticated user", nil)
		return 0, true
	}
	return userId, false
}
