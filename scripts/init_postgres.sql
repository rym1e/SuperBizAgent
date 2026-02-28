-- SuperBizAgent PostgreSQL 数据库初始化脚本
-- 创建数据库和必要的表结构

-- 注意：数据库应该已经通过 createdb 命令创建
-- \c superbiz_agent;

-- 创建 sessions 表 - 存储对话会话信息
CREATE TABLE IF NOT EXISTS sessions (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64),
    title VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建 messages 表 - 存储消息记录
CREATE TABLE IF NOT EXISTS messages (
    id SERIAL PRIMARY KEY,
    session_id VARCHAR(64) REFERENCES sessions(id) ON DELETE CASCADE,
    role VARCHAR(32),
    content TEXT,
    meta_info JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引优化查询性能
CREATE INDEX IF NOT EXISTS idx_messages_session_id ON messages(session_id);
CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages(created_at);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);

-- 创建 tool_calls 表 - 存储工具调用审计日志
CREATE TABLE IF NOT EXISTS tool_calls (
    id SERIAL PRIMARY KEY,
    session_id VARCHAR(64) REFERENCES sessions(id) ON DELETE CASCADE,
    request_id VARCHAR(64),
    tool_name VARCHAR(255),
    input_args JSONB,
    output_result TEXT,
    is_error BOOLEAN DEFAULT FALSE,
    latency_ms BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引优化工具调用查询
CREATE INDEX IF NOT EXISTS idx_tool_calls_session_id ON tool_calls(session_id);
CREATE INDEX IF NOT EXISTS idx_tool_calls_request_id ON tool_calls(request_id);
CREATE INDEX IF NOT EXISTS idx_tool_calls_tool_name ON tool_calls(tool_name);
CREATE INDEX IF NOT EXISTS idx_tool_calls_is_error ON tool_calls(is_error);

-- 创建 audit_logs 表 - 存储审计日志
CREATE TABLE IF NOT EXISTS audit_logs (
    id SERIAL PRIMARY KEY,
    session_id VARCHAR(64) REFERENCES sessions(id) ON DELETE CASCADE,
    role VARCHAR(32),
    content TEXT,
    file_path TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引优化审计查询
CREATE INDEX IF NOT EXISTS idx_audit_logs_session_id ON audit_logs(session_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);

-- 创建 document_metadata 表 - 存储文档元数据
CREATE TABLE IF NOT EXISTS document_metadata (
    id SERIAL PRIMARY KEY,
    session_id VARCHAR(64) REFERENCES sessions(id) ON DELETE CASCADE,
    file_name VARCHAR(255),
    file_path TEXT,
    file_type VARCHAR(32),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引优化文档查询
CREATE INDEX IF NOT EXISTS idx_document_metadata_session_id ON document_metadata(session_id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_file_name ON document_metadata(file_name);

-- 创建数据库用户和权限（可选）
-- CREATE USER superbiz_user WITH PASSWORD 'your_secure_password';
-- GRANT ALL PRIVILEGES ON DATABASE superbiz_agent TO superbiz_user;
-- GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO superbiz_user;
-- GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO superbiz_user;

-- 设置自动更新 updated_at 字段的触发器
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_sessions_updated_at 
    BEFORE UPDATE ON sessions 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

-- 插入一些示例数据（可选）
-- INSERT INTO sessions (id, user_id, title) VALUES 
-- ('sess_001', 'user_001', '测试会话'),
-- ('sess_002', 'user_002', '文档分析会话');

-- INSERT INTO messages (session_id, role, content, meta_info) VALUES 
-- ('sess_001', 'user', '你好，这是一个测试消息', '{"timestamp": "2026-02-21T08:00:00Z"}'),
-- ('sess_001', 'assistant', '你好！我是 SuperBizAgent，很高兴为您服务。', '{}');

-- 验证表结构
\d sessions
\d messages
\d tool_calls
\d audit_logs
\d document_metadata

-- 显示数据库版本
SELECT version();