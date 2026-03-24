package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/FatihKaanAkkus/metrics-aggregation-api/internal/shared/interfaces"
	"github.com/go-playground/validator/v10"
)

type EventsHandler struct {
	validator *validator.Validate
}

func NewEventsHandler() *EventsHandler {
	return &EventsHandler{
		validator: validator.New(),
	}
}

func (h *EventsHandler) PostEvents(w http.ResponseWriter, r *http.Request) {
	var evt interfaces.Event
	if err := json.NewDecoder(r.Body).Decode(&evt); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}

	// Validate struct
	if err := h.validator.Struct(evt); err != nil {
		http.Error(w, "validation failed: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Deduplicate event
	// TODO: Maybe move ttl to config
	ctx := context.Background()
	isNew, err := dedupeService.CheckAndSet(ctx, fmt.Sprintf("dedupe:%s:%s:%d", evt.EventName, evt.UserID, evt.Timestamp), time.Minute)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if !isNew {
		http.Error(w, "duplicate event", http.StatusConflict)
		return
	}

	// Async enqueue to storage
	storageService.EnqueueEvent(evt)

	// log.Printf("Accepted event: %+v\n", evt)
	w.WriteHeader(http.StatusAccepted)
}
