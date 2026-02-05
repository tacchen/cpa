---
name: database-postgresql
description: 专业的PostgreSQL数据库设计和优化技能，涵盖数据库设计原则、索引策略、查询优化、性能监控、分区表、高可用性、备份恢复等。适用于大型项目的数据架构设计。
---

# PostgreSQL 数据库设计与优化技能

为2万行级别的项目提供完整的PostgreSQL数据库设计和优化规范。

## 数据库设计原则

### 规范化与反规范化平衡
```sql
-- 第三范式设计 (3NF) - 用户表
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(50) UNIQUE NOT NULL,
    first_name VARCHAR(50),
    last_name VARCHAR(50),
    role_id BIGINT REFERENCES roles(id),
    department_id BIGINT REFERENCES departments(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 反规范化 - 用户统计表 (用于快速查询)
CREATE TABLE user_stats (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    posts_count INTEGER DEFAULT 0,
    followers_count INTEGER DEFAULT 0,
    following_count INTEGER DEFAULT 0,
    last_activity_at TIMESTAMP WITH TIME ZONE,
    reputation_score INTEGER DEFAULT 0
);
```

### 数据类型选择策略
```sql
-- 精确数值类型
CREATE TABLE financial_records (
    id BIGSERIAL PRIMARY KEY,
    amount NUMERIC(15,2) NOT NULL, -- 精确到分
    currency_code CHAR(3) NOT NULL,
    exchange_rate NUMERIC(10,6),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- JSONB 用于灵活数据结构
CREATE TABLE user_preferences (
    user_id BIGINT PRIMARY KEY REFERENCES users(id),
    preferences JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 数组类型用于标签系统
CREATE TABLE articles (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content TEXT,
    tags TEXT[], -- 标签数组
    published_at TIMESTAMP WITH TIME ZONE,
    author_id BIGINT REFERENCES users(id)
);
```

### 继承表设计
```sql
-- 基础内容表
CREATE TABLE content (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content_type VARCHAR(20) NOT NULL,
    author_id BIGINT REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 文章表继承内容表
CREATE TABLE articles (
    published_at TIMESTAMP WITH TIME ZONE,
    word_count INTEGER,
    category_id BIGINT REFERENCES categories(id)
) INHERITS (content);

-- 视频表继承内容表
CREATE TABLE videos (
    duration INTERVAL,
    video_url VARCHAR(500),
    thumbnail_url VARCHAR(500),
    view_count BIGINT DEFAULT 0
) INHERITS (content);
```

## 索引设计与优化

### 复合索引策略
```sql
-- 用户查询索引
CREATE INDEX idx_users_email_active ON users(email) WHERE is_active = true;
CREATE INDEX idx_users_department_role ON users(department_id, role_id);

-- 文章查询索引
CREATE INDEX idx_articles_author_published ON articles(author_id, published_at DESC);
CREATE INDEX idx_articles_category_published ON articles(category_id, published_at DESC);

-- 全文搜索索引
CREATE INDEX idx_articles_title_content_gin ON articles
USING GIN (to_tsvector('english', title || ' ' || content));

-- JSONB 路径索引
CREATE INDEX idx_user_prefs_theme ON user_preferences ((preferences->>'theme'));
CREATE INDEX idx_user_prefs_notifications ON user_preferences
USING GIN ((preferences->'notifications'));
```

### 部分索引应用
```sql
-- 只索引活跃用户
CREATE INDEX idx_active_users_email ON users(email) WHERE is_active = true;

-- 只索引最近的记录
CREATE INDEX idx_recent_posts ON posts(created_at DESC)
WHERE created_at > CURRENT_TIMESTAMP - INTERVAL '30 days';

-- 条件索引优化
CREATE INDEX idx_unread_notifications ON notifications(user_id, created_at DESC)
WHERE read_at IS NULL;
```

### 函数索引
```sql
-- 邮箱域名索引
CREATE INDEX idx_users_email_domain ON users (substring(email from '@(.*)$'));

-- 大小写不敏感索引
CREATE INDEX idx_users_username_ci ON users (lower(username));

-- 数组包含索引
CREATE INDEX idx_articles_tags_gin ON articles USING GIN (tags);

-- 地理位置索引 (需要 PostGIS 扩展)
CREATE INDEX idx_locations_geom ON locations USING GIST (geom);
```

## 查询优化技巧

### 查询重写优化
```sql
-- 原始查询 (低效)
SELECT u.*, p.title
FROM users u
LEFT JOIN posts p ON u.id = p.author_id
WHERE u.created_at > '2024-01-01'
  AND p.published_at > '2024-01-01';

-- 优化后的查询
SELECT u.*, p.title
FROM users u
LEFT JOIN posts p ON u.id = p.author_id
WHERE u.created_at > '2024-01-01'
  AND (p.published_at > '2024-01-01' OR p.published_at IS NULL);

-- 使用 EXISTS 优化
SELECT u.*
FROM users u
WHERE u.created_at > '2024-01-01'
  AND EXISTS (
      SELECT 1 FROM posts p
      WHERE p.author_id = u.id
        AND p.published_at > '2024-01-01'
  );
```

### CTE 和窗口函数
```sql
-- 使用 CTE 分解复杂查询
WITH user_stats AS (
    SELECT
        author_id,
        COUNT(*) as post_count,
        AVG(length(content)) as avg_content_length,
        MAX(created_at) as last_post_date
    FROM posts
    WHERE published_at >= CURRENT_DATE - INTERVAL '30 days'
    GROUP BY author_id
),
ranked_users AS (
    SELECT
        u.*,
        us.post_count,
        us.avg_content_length,
        us.last_post_date,
        ROW_NUMBER() OVER (ORDER BY us.post_count DESC) as activity_rank
    FROM users u
    LEFT JOIN user_stats us ON u.id = us.author_id
)
SELECT * FROM ranked_users WHERE activity_rank <= 10;
```

### 分页查询优化
```sql
-- 传统分页 (性能差)
SELECT * FROM posts
ORDER BY created_at DESC
LIMIT 20 OFFSET 10000; -- OFFSET 越大性能越差

-- 游标分页 (推荐)
SELECT * FROM posts
WHERE created_at < $1
ORDER BY created_at DESC
LIMIT 20;

-- 索引分页
SELECT * FROM posts
WHERE author_id = $1 AND id < $2
ORDER BY id DESC
LIMIT 20;
```

## 高级特性应用

### 分区表设计
```sql
-- 创建分区表
CREATE TABLE logs (
    id BIGSERIAL,
    level VARCHAR(10),
    message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
) PARTITION BY RANGE (created_at);

-- 创建分区
CREATE TABLE logs_2024_01 PARTITION OF logs
    FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');

CREATE TABLE logs_2024_02 PARTITION OF logs
    FOR VALUES FROM ('2024-02-01') TO ('2024-03-01');

-- 自动创建分区函数
CREATE OR REPLACE FUNCTION create_logs_partition(start_date DATE)
RETURNS VOID AS $$
DECLARE
    partition_name TEXT;
    start_ts TIMESTAMP WITH TIME ZONE;
    end_ts TIMESTAMP WITH TIME ZONE;
BEGIN
    partition_name := 'logs_' || to_char(start_date, 'YYYY_MM');
    start_ts := start_date;
    end_ts := start_date + INTERVAL '1 month';

    EXECUTE format(
        'CREATE TABLE IF NOT EXISTS %I PARTITION OF logs FOR VALUES FROM (%L) TO (%L)',
        partition_name, start_ts, end_ts
    );

    EXECUTE format(
        'CREATE INDEX IF NOT EXISTS idx_%I_created_at ON %I (created_at)',
        partition_name, partition_name
    );
END;
$$ LANGUAGE plpgsql;
```

### 物化视图
```sql
-- 用户统计物化视图
CREATE MATERIALIZED VIEW user_activity_stats AS
SELECT
    u.id,
    u.username,
    u.email,
    COUNT(DISTINCT p.id) as total_posts,
    COUNT(DISTINCT c.id) as total_comments,
    COUNT(DISTINCT l.id) as total_likes_received,
    MAX(GREATEST(p.created_at, c.created_at, l.created_at)) as last_activity,
    AVG(p.view_count) as avg_post_views
FROM users u
LEFT JOIN posts p ON u.id = p.author_id
LEFT JOIN comments c ON u.id = c.author_id
LEFT JOIN likes l ON u.id = l.target_user_id
GROUP BY u.id, u.username, u.email;

-- 创建索引
CREATE UNIQUE INDEX idx_user_activity_stats_id ON user_activity_stats(id);
CREATE INDEX idx_user_activity_stats_last_activity ON user_activity_stats(last_activity DESC);

-- 刷新物化视图
REFRESH MATERIALIZED VIEW CONCURRENTLY user_activity_stats;
```

### 触发器和规则
```sql
-- 自动更新时间戳触发器
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- 审计触发器
CREATE TABLE audit_log (
    id BIGSERIAL PRIMARY KEY,
    table_name TEXT NOT NULL,
    operation TEXT NOT NULL,
    old_values JSONB,
    new_values JSONB,
    changed_by BIGINT REFERENCES users(id),
    changed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE OR REPLACE FUNCTION audit_trigger_function()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        INSERT INTO audit_log (table_name, operation, old_values, changed_by)
        VALUES (TG_TABLE_NAME, TG_OP, row_to_json(OLD), get_current_user_id());
        RETURN OLD;
    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO audit_log (table_name, operation, old_values, new_values, changed_by)
        VALUES (TG_TABLE_NAME, TG_OP, row_to_json(OLD), row_to_json(NEW), get_current_user_id());
        RETURN NEW;
    ELSIF TG_OP = 'INSERT' THEN
        INSERT INTO audit_log (table_name, operation, new_values, changed_by)
        VALUES (TG_TABLE_NAME, TG_OP, row_to_json(NEW), get_current_user_id());
        RETURN NEW;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER audit_users_trigger
    AFTER INSERT OR UPDATE OR DELETE ON users
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_function();
```

## 性能监控和调优

### 系统监控视图
```sql
-- 当前活跃查询
SELECT
    pid,
    usename,
    client_addr,
    client_port,
    query_start,
    state_change,
    state,
    LEFT(query, 100) as query
FROM pg_stat_activity
WHERE state != 'idle'
ORDER BY query_start DESC;

-- 表大小统计
SELECT
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size,
    pg_total_relation_size(schemaname||'.'||tablename) as size_bytes
FROM pg_tables
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- 索引使用统计
SELECT
    schemaname,
    tablename,
    indexname,
    idx_scan,
    idx_tup_read,
    idx_tup_fetch,
    pg_size_pretty(pg_relation_size(indexrelid)) as index_size
FROM pg_stat_user_indexes
ORDER BY idx_scan DESC;
```

### 慢查询分析
```sql
-- 启用查询统计
ALTER SYSTEM SET shared_preload_libraries = 'pg_stat_statements';
ALTER SYSTEM SET pg_stat_statements.track = 'all';
SELECT pg_reload_conf();

-- 查看慢查询
SELECT
    query,
    calls,
    total_time,
    mean_time,
    rows,
    LEFT(query, 100) as query_preview
FROM pg_stat_statements
WHERE mean_time > 1000 -- 超过1秒的查询
ORDER BY mean_time DESC
LIMIT 20;

-- EXPLAIN ANALYZE 示例
EXPLAIN (ANALYZE, BUFFERS, VERBOSE)
SELECT u.username, COUNT(p.id) as post_count
FROM users u
LEFT JOIN posts p ON u.id = p.author_id
WHERE u.created_at > '2024-01-01'
GROUP BY u.id, u.username
ORDER BY post_count DESC
LIMIT 10;
```

### 连接池配置
```sql
-- PostgreSQL 配置优化
ALTER SYSTEM SET max_connections = 200;
ALTER SYSTEM SET shared_buffers = '256MB';
ALTER SYSTEM SET effective_cache_size = '1GB';
ALTER SYSTEM SET work_mem = '4MB';
ALTER SYSTEM SET maintenance_work_mem = '64MB';
ALTER SYSTEM SET checkpoint_completion_target = 0.9;
ALTER SYSTEM SET wal_buffers = '16MB';
ALTER SYSTEM SET default_statistics_target = 100;

-- PgBouncer 配置示例
[databases]
mydb = host=127.0.0.1 port=5432 dbname=mydb

[pgbouncer]
listen_port = 6432
listen_addr = *
auth_type = md5
auth_file = /etc/pgbouncer/userlist.txt
pool_mode = transaction
max_client_conn = 1000
default_pool_size = 20
reserve_pool_size = 5
```

## 高可用性和备份

### 流复制配置
```sql
-- 主库配置
ALTER SYSTEM SET wal_level = replica;
ALTER SYSTEM SET max_wal_senders = 3;
ALTER SYSTEM SET wal_keep_segments = 64;

-- 创建复制用户
CREATE ROLE replica_user WITH REPLICATION PASSWORD 'replica_password' LOGIN;

-- 备库配置
ALTER SYSTEM SET hot_standby = on;

-- 恢复配置
echo "primary_conninfo = 'host=primary_host port=5432 user=replica_user password=replica_password'" > /var/lib/postgresql/data/recovery.conf
echo "standby_mode = 'on'" >> /var/lib/postgresql/data/recovery.conf
```

### 备份策略
```bash
#!/bin/bash
# 每日全量备份
BACKUP_DIR="/var/backups/postgresql"
DATE=$(date +%Y%m%d_%H%M%S)

# 全量备份
pg_dumpall -h localhost -U postgres | gzip > $BACKUP_DIR/full_backup_$DATE.sql.gz

# 单个数据库备份
pg_dump -h localhost -U postgres -d mydb -Fc > $BACKUP_DIR/mydb_$DATE.dump

# WAL 归档备份
rsync -av /var/lib/postgresql/data/pg_wal/ $BACKUP_DIR/wal_$DATE/

# 清理旧备份 (保留7天)
find $BACKUP_DIR -name "*.gz" -mtime +7 -delete
find $BACKUP_DIR -name "*.dump" -mtime +7 -delete
```

### PITR (时间点恢复)
```sql
-- 启用 WAL 归档
ALTER SYSTEM SET archive_mode = on;
ALTER SYSTEM SET archive_command = 'cp %p /var/lib/postgresql/archive/%f';

-- 创建基础备份
SELECT pg_start_backup('base_backup');
-- 使用操作系统命令复制数据目录
SELECT pg_stop_backup();

-- 时间点恢复配置
echo "restore_command = 'cp /var/lib/postgresql/archive/%f %p'" > recovery.conf
echo "recovery_target_time = '2024-01-15 14:30:00'" >> recovery.conf
```

## 扩展和插件

### 常用扩展安装
```sql
-- 安装扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_stat_statements";
CREATE EXTENSION IF NOT EXISTS "pg_buffercache";
CREATE EXTENSION IF NOT EXISTS "pg_prewarm";
CREATE EXTENSION IF NOT EXISTS "tablefunc";

-- PostGIS (地理空间数据)
CREATE EXTENSION IF NOT EXISTS "postgis";

-- 全文搜索增强
CREATE EXTENSION IF NOT EXISTS "unaccent";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
```

### 自定义函数和操作符
```sql
-- 模糊匹配函数
CREATE OR REPLACE FUNCTION fuzzy_match(text, text)
RETURNS boolean AS $$
BEGIN
    RETURN $1 % $2 OR $1 @@ plainto_tsquery('english', $2);
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- 自定义聚合函数
CREATE OR REPLACE FUNCTION array_agg_distinct(anyarray)
RETURNS anyarray AS $$
    SELECT array_agg(DISTINCT x) FROM unnest($1) t(x);
$$ LANGUAGE SQL;

-- 自定义类型
CREATE TYPE user_status AS ENUM ('active', 'inactive', 'banned');

-- 自定义域
CREATE DOMAIN email_address AS VARCHAR(255)
CHECK (VALUE ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$');
```

## 安全最佳实践

### 行级安全 (RLS)
```sql
-- 启用行级安全
ALTER TABLE posts ENABLE ROW LEVEL SECURITY;

-- 创建策略
CREATE POLICY posts_owner_policy ON posts
    FOR ALL USING (author_id = current_user_id());

CREATE POLICY posts_public_read ON posts
    FOR SELECT USING (published_at IS NOT NULL);

-- 管理员策略
CREATE POLICY posts_admin_policy ON posts
    FOR ALL USING (
        EXISTS (
            SELECT 1 FROM users
            WHERE id = current_user_id()
            AND role = 'admin'
        )
    );
```

### 数据加密
```sql
-- pgcrypto 扩展加密
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- 加密敏感数据
UPDATE users
SET encrypted_ssn = pgp_sym_encrypt(ssn, 'encryption_key')
WHERE id = $1;

-- 解密数据
SELECT id, pgp_sym_decrypt(encrypted_ssn, 'encryption_key') as ssn
FROM users
WHERE id = $1;
```

### 审计和监控
```sql
-- 审计触发器函数
CREATE OR REPLACE FUNCTION audit.audit_trigger()
RETURNS trigger AS $$
DECLARE
    audit_row audit.logged_actions;
    include_values boolean;
    log_diffs boolean;
    h_old hstore;
    h_new hstore;
    excluded_cols text[] = ARRAY[]::text[];
BEGIN
    -- 审计逻辑实现
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- 审计配置
ALTER TABLE users SET (log_statement = 'all');
```

这个数据库技能提供了完整的PostgreSQL设计和优化规范，涵盖了从基础设计到高级特性的各个方面。需要配合应用层技能一起使用以实现完整的数据架构。