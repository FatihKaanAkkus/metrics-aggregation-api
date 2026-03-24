CREATE TABLE metrics.events (
    event_name String,
    channel String,
    campaign_id String,
    user_id String,
    ts DateTime64(3, 'UTC'),
    tags Array(String),
    metadata JSON
)
ENGINE = MergeTree()
ORDER BY (event_name, user_id, ts);