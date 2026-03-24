CREATE TABLE IF NOT EXISTS metrics.hourly_agg (
  event_name String,
  hour DateTime64(3, 'UTC'),
  channel String,
  total UInt64,
  unique_users AggregateFunction(uniqCombined, String)
) ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(hour)
ORDER BY (event_name, hour, channel);