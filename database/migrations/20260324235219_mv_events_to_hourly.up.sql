CREATE MATERIALIZED VIEW IF NOT EXISTS metrics.mv_events_to_hourly
TO metrics.hourly_agg
AS
SELECT
  event_name,
  toStartOfHour(ts) AS hour,
  channel,
  count() AS total,
  uniqCombinedState(user_id) AS unique_users
FROM metrics.events
GROUP BY event_name, hour, channel;