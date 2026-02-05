-- Auto-generated SQL schema based on GORM models for PostgreSQL

-- Table: feeds
CREATE TABLE IF NOT EXISTS feeds (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,
    name VARCHAR(255) NOT NULL,
    url VARCHAR(1024) NOT NULL UNIQUE,
    last_fetched_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT TRUE
);

CREATE INDEX IF NOT EXISTS idx_feeds_deleted_at ON feeds(deleted_at);

-- Table: news
CREATE TABLE IF NOT EXISTS news (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,
    feed_id BIGINT,
    title VARCHAR(255) NOT NULL,
    link VARCHAR(1024) NOT NULL UNIQUE,
    content TEXT,
    published_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT fk_news_feed FOREIGN KEY (feed_id) REFERENCES feeds(id) ON DELETE SET NULL ON UPDATE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_news_deleted_at ON news(deleted_at);
CREATE INDEX IF NOT EXISTS idx_news_feed_id ON news(feed_id);

-- Table: news_analyses
CREATE TABLE IF NOT EXISTS news_analyses (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,
    news_id BIGINT NOT NULL UNIQUE,
    summary TEXT,
    sentiment VARCHAR(50),
    keywords JSON,
    category VARCHAR(100),
    CONSTRAINT fk_news_analyses_news FOREIGN KEY (news_id) REFERENCES news(id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_news_analyses_deleted_at ON news_analyses(deleted_at);

-- Table: users
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,
    username VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);
