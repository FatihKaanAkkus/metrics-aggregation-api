CREATE TABLE IF NOT EXISTS metrics.daily_agg (
  event_name String,
  day Date,
  channel String,
  total UInt64,
  unique_users AggregateFunction(uniqCombined, String)
) ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(day)
ORDER BY (event_name, day, channel);