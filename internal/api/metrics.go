package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/FatihKaanAkkus/metrics-aggregation-api/internal/metrics"
	"github.com/go-playground/validator/v10"
)

type MetricsQuery struct {
	EventName string   `validate:"required"`
	From      string   `validate:"required,datetime=2006-01-02T15:04:05Z07:00"`
	To        string   `validate:"required,datetime=2006-01-02T15:04:05Z07:00"`
	GroupBy   []string `validate:"dive,oneof=hour day channel"`
	Uniq      string   `validate:"omitempty,oneof=approx exact"`
	Limit     int      `validate:"omitempty,min=1,max=10000"`
	TimeoutMs int      `validate:"omitempty,min=100,max=60000"`
}

type MetricsHandler struct {
	MetricsSvc *metrics.Service
	validator  *validator.Validate
}

func NewMetricsHandler(ms *metrics.Service) *MetricsHandler {
	return &MetricsHandler{
		MetricsSvc: ms,
		validator:  validator.New(),
	}
}

func (h *MetricsHandler) GetMetrics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit := 1000
	if l := q.Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}
	timeout := 10000 // ms
	if t := q.Get("timeout_ms"); t != "" {
		if v, err := strconv.Atoi(t); err == nil {
			timeout = v
		}
	}

	req := MetricsQuery{
		EventName: q.Get("event_name"),
		From:      q.Get("from"),
		To:        q.Get("to"),
		GroupBy:   splitCSV(q.Get("group_by")),
		Uniq:      q.Get("uniq"),
		Limit:     limit,
		TimeoutMs: timeout,
	}

	// Validate struct
	if err := h.validator.Struct(req); err != nil {
		http.Error(w, "validation failed: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Parse times after validation
	from, _ := time.Parse(time.RFC3339, req.From)
	to, _ := time.Parse(time.RFC3339, req.To)

	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(req.TimeoutMs)*time.Millisecond)
	defer cancel()

	resp, err := h.MetricsSvc.QueryMetrics(ctx, metrics.QueryRequest{
		EventName: req.EventName,
		From:      from,
		To:        to,
		GroupBy:   req.GroupBy,
		UniqMode:  defaultUniq(req.Uniq),
		Limit:     req.Limit,
		Timeout:   time.Duration(req.TimeoutMs) * time.Millisecond,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	out := []string{}
	for _, part := range strings.Split(s, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func defaultUniq(u string) string {
	if u == "" {
		return "approx"
	}
	return u
}
