package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"feature-flag-service/internal/model"
	"feature-flag-service/internal/service"
	"net/http"
	"strings"
)

type FlagHandler struct {
	svc service.FlagServiceInterface
}

// contructor
func NewFlagHandler(svc service.FlagServiceInterface) *FlagHandler {
	return &FlagHandler{svc: svc}
}

type createFlagRequest struct {
	AppName     string `json:"app_name,omitempty"`
	Key         string `json:"key"`
	Environment string `json:"environment,omitempty"`
	Enabled     bool   `json:"enabled"`
}

type toggleFlagRequest struct {
	Enabled bool `json:"enabled"`
}

func normalizeEnvironment(raw string) string {
	normalized := strings.TrimSpace(raw)
	if normalized == "" {
		return string(model.EnvironmentProd)
	}
	return normalized
}

func normalizeAppName(raw string) string {
	normalized := strings.TrimSpace(raw)
	if normalized == "" {
		return "default"
	}
	return normalized
}

func validateEnvironment(w http.ResponseWriter, env string) (string, bool) {
	normalized := normalizeEnvironment(env)
	if !model.IsValidEnvironment(normalized) {
		http.Error(w, "invalid environment: allowed values are prod or staging", http.StatusBadRequest)
		return "", false
	}
	return normalized, true
}

func validateAppName(w http.ResponseWriter, appName string) (string, bool) {
	normalized := normalizeAppName(appName)
	if normalized == "" {
		http.Error(w, "app_name is required", http.StatusBadRequest)
		return "", false
	}
	return normalized, true
}

func decodeJSON(r *http.Request, target any) error {
	return json.NewDecoder(r.Body).Decode(target)
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}

func (h *FlagHandler) HandleLegacyFlags(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.CreateFlag(w, r)
	case http.MethodGet:
		h.GetFlags(w, r)
	case http.MethodPut:
		h.ToggleFlag(w, r)
	case http.MethodDelete:
		h.DeleteFlag(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *FlagHandler) CreateFlag(w http.ResponseWriter, r *http.Request) {
	var req createFlagRequest
	if err := decodeJSON(r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	env := r.URL.Query().Get("environment")
	if req.Environment != "" {
		env = req.Environment
	}
	h.createFlagForEnvironment(w, r, "", env, req)
}

func (h *FlagHandler) ToggleFlag(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.URL.Query().Get("key"))
	if key == "" {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}

	env, ok := validateEnvironment(w, r.URL.Query().Get("environment"))
	if !ok {
		return
	}

	appName, ok := validateAppName(w, r.URL.Query().Get("app_name"))
	if !ok {
		return
	}

	var req toggleFlagRequest
	if err := decodeJSON(r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	h.toggleFlagForEnvironment(w, r, appName, env, key, req)
}

func (h *FlagHandler) DeleteFlag(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.URL.Query().Get("key"))
	if key == "" {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}

	env, ok := validateEnvironment(w, r.URL.Query().Get("environment"))
	if !ok {
		return
	}

	appName, ok := validateAppName(w, r.URL.Query().Get("app_name"))
	if !ok {
		return
	}

	h.deleteFlagForEnvironment(w, r, appName, env, key)
}

func (h *FlagHandler) GetFlags(w http.ResponseWriter, r *http.Request) {
	env, ok := validateEnvironment(w, r.URL.Query().Get("environment"))
	if !ok {
		return
	}

	appName, ok := validateAppName(w, r.URL.Query().Get("app_name"))
	if !ok {
		return
	}

	h.getFlagsForEnvironment(w, r, appName, env)
}

// HandleEnvironmentFlags supports:
// - GET  /environments/{environment}/flags
// - POST /environments/{environment}/flags
// - PUT  /environments/{environment}/flags/{key}
func (h *FlagHandler) HandleEnvironmentFlags(w http.ResponseWriter, r *http.Request) {
	appName, env, key, ok := parseAppEnvironmentPath(r.URL.Path)
	if ok {
		appName, ok = validateAppName(w, appName)
		if !ok {
			return
		}
	} else {
		env, key, ok = parseEnvironmentPath(r.URL.Path)
		appName = normalizeAppName(r.URL.Query().Get("app_name"))
	}
	if !ok {
		http.NotFound(w, r)
		return
	}

	env, ok = validateEnvironment(w, env)
	if !ok {
		return
	}

	switch r.Method {
	case http.MethodGet:
		if key != "" {
			http.NotFound(w, r)
			return
		}
		h.getFlagsForEnvironment(w, r, appName, env)
	case http.MethodPost:
		if key != "" {
			http.NotFound(w, r)
			return
		}
		var req createFlagRequest
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		h.createFlagForEnvironment(w, r, appName, env, req)
	case http.MethodPut:
		if key == "" {
			http.NotFound(w, r)
			return
		}
		var req toggleFlagRequest
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		h.toggleFlagForEnvironment(w, r, appName, env, key, req)
	case http.MethodDelete:
		if key == "" {
			http.NotFound(w, r)
			return
		}
		h.deleteFlagForEnvironment(w, r, appName, env, key)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *FlagHandler) getFlagsForEnvironment(w http.ResponseWriter, r *http.Request, appName string, env string) {
	flags, stale, err := h.svc.GetFlags(r.Context(), appName, env)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	if stale {
		w.Header().Set("X-Data-Source", "stale-cache")
		w.Header().Set("Warning", `110 - "Response is stale"`)
	}
	writeJSON(w, flags)
}

func (h *FlagHandler) createFlagForEnvironment(w http.ResponseWriter, r *http.Request, appName string, env string, req createFlagRequest) {
	if strings.TrimSpace(req.AppName) != "" {
		appName = req.AppName
	}
	if strings.TrimSpace(appName) == "" {
		appName = r.URL.Query().Get("app_name")
	}
	if pathAppName, _, _, ok := parseAppEnvironmentPath(r.URL.Path); ok && strings.TrimSpace(pathAppName) != "" {
		appName = pathAppName
	}
	appName, ok := validateAppName(w, appName)
	if !ok {
		return
	}

	env, ok = validateEnvironment(w, env)
	if !ok {
		return
	}

	if strings.TrimSpace(req.Key) == "" {
		http.Error(w, "key is required", http.StatusBadRequest)
		return
	}

	flag := model.FeatureFlag{
		AppName:     appName,
		Key:         strings.TrimSpace(req.Key),
		Environment: model.Environment(env),
		Status:      model.FlagStatusActive,
		Enabled:     req.Enabled,
	}

	if err := h.svc.CreateFlag(r.Context(), flag); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			http.Error(w, "flag key already exists in this environment", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *FlagHandler) toggleFlagForEnvironment(w http.ResponseWriter, r *http.Request, appName string, env string, key string, req toggleFlagRequest) {
	if strings.TrimSpace(key) == "" {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}

	if err := h.svc.ToggleFlag(r.Context(), appName, env, key, req.Enabled); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "flag not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *FlagHandler) deleteFlagForEnvironment(w http.ResponseWriter, r *http.Request, appName string, env string, key string) {
	if strings.TrimSpace(key) == "" {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}

	if err := h.svc.DeleteFlag(r.Context(), appName, env, key); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "flag not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseEnvironmentPath(path string) (environment string, key string, ok bool) {
	trimmed := strings.Trim(path, "/")
	parts := strings.Split(trimmed, "/")
	if len(parts) != 3 && len(parts) != 4 {
		return "", "", false
	}
	if parts[0] != "environments" || parts[2] != "flags" {
		return "", "", false
	}
	if len(parts) == 4 {
		return parts[1], parts[3], true
	}
	return parts[1], "", true
}

func parseAppEnvironmentPath(path string) (appName string, environment string, key string, ok bool) {
	trimmed := strings.Trim(path, "/")
	parts := strings.Split(trimmed, "/")
	if len(parts) != 5 && len(parts) != 6 {
		return "", "", "", false
	}
	if parts[0] != "apps" || parts[2] != "environments" || parts[4] != "flags" {
		return "", "", "", false
	}
	if len(parts) == 6 {
		return parts[1], parts[3], parts[5], true
	}
	return parts[1], parts[3], "", true
}
