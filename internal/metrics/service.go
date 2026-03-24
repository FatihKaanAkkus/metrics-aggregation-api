package metrics

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type QueryRequest struct {
	EventName string
	From      time.Time
	To        time.Time
	GroupBy   []string // validated tokens: "hour","day","channel"
	UniqMode  string   // "approx"|"exact"
	Limit     int
	Timeout   time.Duration
}

type Row struct {
	GroupKey string `json:"group_key"`
	Channel  string `json:"channel,omitempty"`
	Total    uint64 `json:"total"`
	Unique   uint64 `json:"unique"`
}

type QueryResponse struct {
	EventName string    `json:"event_name"`
	From      time.Time `json:"from"`
	To        time.Time `json:"to"`
	GroupBy   []string  `json:"group_by"`
	Limit     int       `json:"limit"`
	Rows      []Row     `json:"rows"`
}

type Service struct {
	conn           clickhouse.Conn
	hourlyTable    string
	dailyTable     string
	defaultTimeout time.Duration
	maxLimit       int
}

func NewService(conn clickhouse.Conn, hourlyTable, dailyTable string) *Service {
	return &Service{
		conn:           conn,
		hourlyTable:    hourlyTable,
		dailyTable:     dailyTable,
		defaultTimeout: 10 * time.Second,
		maxLimit:       10000,
	}
}

func (s *Service) QueryMetrics(ctx context.Context, req QueryRequest) (QueryResponse, error) {
	// Input validation
	// TODO: Should use validation package for this
	if req.EventName == "" {
		return QueryResponse{}, errors.New("event_name is required")
	}
	if !req.From.Before(req.To) {
		return QueryResponse{}, errors.New("from must be before to")
	}

	if req.Limit <= 0 || req.Limit > s.maxLimit {
		req.Limit = 1000 // default limit
	}
	if req.Timeout <= 0 {
		req.Timeout = s.defaultTimeout
	}

	useMaterializedView := s.shouldUseMaterializedView(req.GroupBy, req.From, req.To)

	var sqlQuery string
	var args []interface{}
	if useMaterializedView {
		sqlQuery, args = s.buildMaterializedViewQuery(req)
	} else {
		sqlQuery, args = s.buildRawQuery(req)
	}

	ctx, cancel := context.WithTimeout(context.Background(), req.Timeout)
	defer cancel()

	rows, err := s.conn.Query(ctx, sqlQuery, args...)
	if err != nil {
		return QueryResponse{}, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	resp := QueryResponse{
		EventName: req.EventName,
		From:      req.From,
		To:        req.To,
		GroupBy:   req.GroupBy,
		Limit:     req.Limit,
		Rows:      make([]Row, 0),
	}

	for rows.Next() {
		// Expect columns: group_key, channel, total_count, unique_users
		var groupKey string
		var channel string
		var total uint64
		var unique uint64

		if err := rows.Scan(&groupKey, &channel, &total, &unique); err != nil {
			return QueryResponse{}, fmt.Errorf("scan error: %w", err)
		}

		respRows := Row{
			GroupKey: groupKey,
			Channel:  channel,
			Total:    total,
			Unique:   unique,
		}
		resp.Rows = append(resp.Rows, respRows)
	}

	if err := rows.Err(); err != nil {
		return QueryResponse{}, fmt.Errorf("rows error: %w", err)
	}

	return resp, nil
}

// Decide whether to use materialized view based on groupBy and time range
func (s *Service) shouldUseMaterializedView(groupBy []string, from, to time.Time) bool {
	if len(groupBy) == 0 {
		return false
	}
	for _, g := range groupBy {
		if (g == "hour" || g == "day") && to.Sub(from) >= time.Hour {
			return true
		}
	}
	return false
}

// Builds a SQL query against the hourly (or daily, etc.) aggregated table
func (s *Service) buildMaterializedViewQuery(req QueryRequest) (string, []interface{}) {
	// We assume hourlyTable has columns: event_name, hour DateTime, channel String, total UInt64, unique_users UInt64
	// This query aggregates sums across the materialized view.
	sql := fmt.Sprintf(`
        SELECT toString(hour) AS group_key, channel, SUM(total) AS total_count, uniqCombinedMerge(unique_users) AS unique_users
        FROM %s
        WHERE event_name = ? AND hour BETWEEN ? AND ?
        GROUP BY group_key, channel
        ORDER BY group_key, channel
        LIMIT ?
    `, s.hourlyTable)

	args := []interface{}{req.EventName, req.From, req.To, req.Limit}
	return sql, args
}

// Builds a SQL query against the raw events table with GROUP BY and aggregation
// This is more expensive but can handle arbitrary groupings and time ranges.
func (s *Service) buildRawQuery(req QueryRequest) (string, []interface{}) {
	uniqExpr := "uniqCombined(user_id)"
	if req.UniqMode == "exact" {
		uniqExpr = "uniqExact(user_id)"
	}

	selectParts := []string{}
	groupParts := []string{}
	orderParts := []string{}

	// Always provide group_key and channel columns in SELECT, even if not grouped by them
	groupByHour := false
	groupByDay := false
	groupByChannel := false
	for _, g := range req.GroupBy {
		switch g {
		case "hour":
			groupByHour = true
		case "day":
			groupByDay = true
		case "channel":
			groupByChannel = true
		}
	}

	// Determine group_key logic
	if groupByHour {
		selectParts = append(selectParts, "toStartOfHour(ts) AS group_key")
		groupParts = append(groupParts, "group_key")
		orderParts = append(orderParts, "group_key")
	} else if groupByDay {
		selectParts = append(selectParts, "toStartOfDay(ts) AS group_key")
		groupParts = append(groupParts, "group_key")
		orderParts = append(orderParts, "group_key")
	} else if groupByChannel {
		selectParts = append(selectParts, "channel AS group_key")
		groupParts = append(groupParts, "group_key")
		orderParts = append(orderParts, "group_key")
	} else {
		selectParts = append(selectParts, "'' AS group_key")
	}

	// Always select channel column (if not grouped by channel, will be empty string)
	if groupByChannel {
		selectParts = append(selectParts, "channel")
		if !slices.Contains(groupParts, "channel") {
			groupParts = append(groupParts, "channel")
		}
		if !slices.Contains(orderParts, "channel") {
			orderParts = append(orderParts, "channel")
		}
	} else {
		selectParts = append(selectParts, "'' AS channel")
	}

	selectParts = append(selectParts, "count() AS total_count", uniqExpr+" AS unique_users")

	sql := "SELECT " + strings.Join(selectParts, ", ") +
		" FROM events WHERE event_name = ? AND ts BETWEEN ? AND ?"

	if len(groupParts) > 0 {
		sql += " GROUP BY " + strings.Join(groupParts, ", ")
		sql += " ORDER BY " + strings.Join(orderParts, ", ")
	}

	sql += " LIMIT ?"

	args := []interface{}{req.EventName, req.From, req.To, req.Limit}
	return sql, args
}
