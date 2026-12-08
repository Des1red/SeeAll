CREATE TABLE IF NOT EXISTS analytics_visitors (
    id TEXT NOT NULL PRIMARY KEY,

    first_seen_at INTEGER NOT NULL,
    last_seen_at INTEGER NOT NULL,

    CHECK (last_seen_at >= first_seen_at)
);

CREATE TABLE IF NOT EXISTS analytics_sessions (
    id TEXT NOT NULL PRIMARY KEY,
    visitor_id TEXT NOT NULL,

    started_at INTEGER NOT NULL,
    last_seen_at INTEGER NOT NULL,

    UNIQUE (id, visitor_id),

    CHECK (last_seen_at >= started_at),

    FOREIGN KEY (visitor_id)
        REFERENCES analytics_visitors(id)
        ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS analytics_events (
    id TEXT NOT NULL PRIMARY KEY,

    session_id TEXT NOT NULL,
    visitor_id TEXT NOT NULL,

    event_type TEXT NOT NULL CHECK (
        event_type IN (
            'page_view',
            'link_click',
            'session_start',
            'heartbeat'
        )
    ),

    category TEXT,

    article_id TEXT,
    article_title TEXT,
    article_url TEXT,
    source TEXT,

    created_at INTEGER NOT NULL,

    CHECK (
        (
            event_type IN ('page_view', 'link_click')
            AND category IS NOT NULL
            AND category <> ''
        )
        OR
        (
            event_type IN ('session_start', 'heartbeat')
            AND category IS NULL
        )
    ),

    CHECK (
        (
            event_type = 'link_click'
            AND article_id IS NOT NULL
            AND article_id <> ''
            AND article_title IS NOT NULL
            AND article_title <> ''
            AND article_url IS NOT NULL
            AND article_url <> ''
            AND source IS NOT NULL
            AND source <> ''
        )
        OR
        (
            event_type <> 'link_click'
            AND article_id IS NULL
            AND article_title IS NULL
            AND article_url IS NULL
            AND source IS NULL
        )
    ),

    FOREIGN KEY (session_id, visitor_id)
        REFERENCES analytics_sessions(id, visitor_id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_analytics_visitors_first_seen
ON analytics_visitors(first_seen_at);

CREATE INDEX IF NOT EXISTS idx_analytics_visitors_last_seen
ON analytics_visitors(last_seen_at);

CREATE INDEX IF NOT EXISTS idx_analytics_sessions_visitor_started
ON analytics_sessions(visitor_id, started_at);

CREATE INDEX IF NOT EXISTS idx_analytics_sessions_started
ON analytics_sessions(started_at);

CREATE INDEX IF NOT EXISTS idx_analytics_events_type_created
ON analytics_events(event_type, created_at);

CREATE INDEX IF NOT EXISTS idx_analytics_events_visitor_created
ON analytics_events(visitor_id, created_at);

CREATE INDEX IF NOT EXISTS idx_analytics_events_session_visitor
ON analytics_events(session_id, visitor_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_analytics_events_session_start
ON analytics_events(session_id)
WHERE event_type = 'session_start';

CREATE INDEX IF NOT EXISTS idx_analytics_events_created
ON analytics_events(created_at);