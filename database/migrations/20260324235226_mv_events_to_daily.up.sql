CREATE MATERIALIZED VIEW IF NOT EXISTS metrics.mv_events_to_daily
TO metrics.daily_agg
AS
SELECT
  event_name,
  toDate(ts) AS day,
  channel,
  count() AS total,
  uniqCombinedState(user_id) AS unique_users
FROM metrics.events
GROUP BY event_name, day, channel;