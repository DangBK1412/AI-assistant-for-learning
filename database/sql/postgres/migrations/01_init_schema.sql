-- Kích hoạt extension hỗ trợ lưu trữ vector (Yêu cầu image pgvector)
CREATE EXTENSION IF NOT EXISTS vector;

-- =========================
-- 0. FUNCTIONS & TRIGGERS
-- =========================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- =========================
-- 1. USERS & SESSIONS
-- =========================
CREATE TABLE users (
    id            SERIAL PRIMARY KEY,
    username      VARCHAR(50)  UNIQUE NOT NULL,
    password_hash TEXT         NOT NULL,
    full_name     VARCHAR(100),
    role          VARCHAR(20)  CHECK (role IN ('admin', 'teacher', 'student')),
    email         VARCHAR(100),
    is_active     BOOLEAN      DEFAULT TRUE,
    created_at    TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_sessions (
    id            SERIAL PRIMARY KEY,
    user_id       INTEGER   REFERENCES users(id) ON DELETE CASCADE,
    refresh_token VARCHAR(255) UNIQUE NOT NULL,
    expires_at    TIMESTAMP NOT NULL,
    user_agent    TEXT,
    ip_address    INET,
    is_revoked    BOOLEAN   DEFAULT FALSE,
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- 2. ACADEMIC STRUCTURE
-- =========================
CREATE TABLE semesters (
    id            SERIAL PRIMARY KEY,
    academic_year VARCHAR(20)  NOT NULL,
    term          INTEGER      NOT NULL,
    is_active     BOOLEAN      DEFAULT FALSE,
    start_date    TIMESTAMP,
    end_date      TIMESTAMP,
    created_at    TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE classes (
    id           SERIAL PRIMARY KEY,
    class_name   VARCHAR(50) NOT NULL,
    grade_level  INTEGER     CHECK (grade_level BETWEEN 6 AND 9),
    teacher_id   INTEGER     REFERENCES users(id) ON DELETE SET NULL,
    semester_id  INTEGER     NOT NULL REFERENCES semesters(id) ON DELETE CASCADE,
    created_at   TIMESTAMP   DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP   DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE class_enrollments (
    id          SERIAL PRIMARY KEY,
    student_id  INTEGER   REFERENCES users(id)   ON DELETE CASCADE,
    class_id    INTEGER   REFERENCES classes(id)  ON DELETE CASCADE,
    enrolled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- 3. DOCUMENTS & AI KNOWLEDGE
-- =========================
CREATE TABLE documents (
    id                SERIAL PRIMARY KEY,
    file_name         VARCHAR(255) NOT NULL,
    title             VARCHAR(255) NOT NULL,
    file_path         TEXT         NOT NULL,
    file_size         BIGINT,
    mime_type         VARCHAR(100),
    uploaded_by       INTEGER      REFERENCES users(id)    ON DELETE SET NULL,
    class_id          INTEGER      REFERENCES classes(id)  ON DELETE CASCADE,
    grade_level       INTEGER,
    processing_status VARCHAR(20)  DEFAULT 'pending'
                      CHECK (processing_status IN ('pending','processing','completed','failed')),
    created_at        TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at        TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

-- Lưu trữ các đoạn văn bản đã nhúng Vector
-- Tách theo cấu trúc ngữ nghĩa: Chương → Mục → Chủ đề (semantic chunking)
CREATE TABLE document_chunks (
    id          SERIAL PRIMARY KEY,
    document_id INTEGER    REFERENCES documents(id) ON DELETE CASCADE,

    -- Nội dung
    content     TEXT       NOT NULL,   -- text gốc (không có header breadcrumb)
    embedding   VECTOR(768),

    -- Vị trí vật lý trong file
    page_start  INTEGER    DEFAULT 0,  -- trang bắt đầu của chunk
    page_end    INTEGER    DEFAULT 0,  -- trang kết thúc của chunk
    page_number INTEGER,               -- giữ lại để tương thích code cũ

    -- Cấu trúc ngữ nghĩa (semantic chunking)
    chapter     TEXT       DEFAULT '', -- ví dụ: "Chương 1: Số tự nhiên"
    section     TEXT       DEFAULT '', -- ví dụ: "§2 Phép cộng và phép trừ"
    topic       TEXT       DEFAULT '', -- ví dụ: "Ví dụ: Tính tổng hai số"
    chunk_index INTEGER    DEFAULT 0,  -- thứ tự chunk trong tài liệu

    created_at  TIMESTAMP  DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- 4. TOPICS & QUESTION BANK
-- =========================
CREATE TABLE topics (
    id          SERIAL PRIMARY KEY,
    parent_id   INTEGER    REFERENCES topics(id),
    topic_name  VARCHAR(255) NOT NULL,
    grade_level INTEGER,
    created_at  TIMESTAMP  DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP  DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE questions (
    id         SERIAL PRIMARY KEY,
    topic_id   INTEGER    REFERENCES topics(id),
    content    TEXT       NOT NULL,
    difficulty VARCHAR(20) CHECK (difficulty IN ('easy', 'medium', 'hard')),
    solution   TEXT,
    created_at TIMESTAMP  DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP  DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- 5. CHAT & AI REASONING
-- =========================
CREATE TABLE chat_sessions (
    id             SERIAL PRIMARY KEY,
    student_id     INTEGER    REFERENCES users(id)   ON DELETE CASCADE,
    class_id       INTEGER    REFERENCES classes(id) ON DELETE SET NULL,
    title          VARCHAR(255),
    session_status VARCHAR(20) DEFAULT 'active',
    created_at     TIMESTAMP  DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMP  DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE messages (
    id              SERIAL PRIMARY KEY,
    session_id      INTEGER    REFERENCES chat_sessions(id) ON DELETE CASCADE,
    sender_role     VARCHAR(20) CHECK (sender_role IN ('user', 'assistant')),
    content         TEXT       NOT NULL,
    message_type    VARCHAR(20) DEFAULT 'text',
    ocr_data        JSONB,
    reasoning_steps JSONB,
    context_used    JSONB,
    rating          INTEGER    CHECK (rating BETWEEN 1 AND 5),
    created_at      TIMESTAMP  DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP  DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- 6. STUDENT MONITORING & PROGRESS
-- =========================
CREATE TABLE mistake_logs (
    id           SERIAL PRIMARY KEY,
    student_id   INTEGER    NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    class_id     INTEGER    REFERENCES classes(id)           ON DELETE SET NULL,
    topic_id     INTEGER    REFERENCES topics(id)            ON DELETE SET NULL,
    mistake_type VARCHAR(100),
    metadata     JSONB,
    message_id   INTEGER    REFERENCES messages(id)          ON DELETE SET NULL,
    created_at   TIMESTAMP  DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE student_progress (
    id            SERIAL PRIMARY KEY,
    student_id    INTEGER    NOT NULL REFERENCES users(id)   ON DELETE CASCADE,
    topic_id      INTEGER    NOT NULL REFERENCES topics(id)  ON DELETE CASCADE,
    mastery_score FLOAT      DEFAULT 0.0
                  CHECK (mastery_score BETWEEN 0.0 AND 1.0),
    recorded_at   DATE       DEFAULT CURRENT_DATE,
    UNIQUE (student_id, topic_id, recorded_at)
);

-- =========================
-- 7. AI FEEDBACK & CONFIG
-- =========================
CREATE TABLE ai_feedbacks (
    id                SERIAL PRIMARY KEY,
    user_id           INTEGER    REFERENCES users(id)    ON DELETE SET NULL,
    message_id        INTEGER    REFERENCES messages(id) ON DELETE CASCADE,
    feedback_category VARCHAR(50) NOT NULL
                      CHECK (feedback_category IN (
                          'error', 'inaccurate', 'other', 'correct_but_complex'
                      )),
    rating            INTEGER    CHECK (rating BETWEEN 1 AND 5),
    comment           TEXT,
    review_status     VARCHAR(20) DEFAULT 'pending'
                      CHECK (review_status IN ('pending','reviewed','ignored','applied')),
    reviewer_note     TEXT,
    reviewed_by       INTEGER    REFERENCES users(id) ON DELETE SET NULL,
    created_at        TIMESTAMP  DEFAULT CURRENT_TIMESTAMP,
    updated_at        TIMESTAMP  DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE ai_configs (
    id               SERIAL PRIMARY KEY,
    class_id         INTEGER    NOT NULL UNIQUE REFERENCES classes(id) ON DELETE CASCADE,
    detail_level     INTEGER    DEFAULT 3 CHECK (detail_level     BETWEEN 1 AND 5),
    prompt_frequency INTEGER    DEFAULT 3 CHECK (prompt_frequency BETWEEN 1 AND 5),
    difficulty_level INTEGER    DEFAULT 2 CHECK (difficulty_level BETWEEN 1 AND 5),
    is_active        BOOLEAN    DEFAULT TRUE,
    created_at       TIMESTAMP  DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP  DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- INDEXES
-- =========================

-- Vector search (HNSW — tìm kiếm gần đúng nhanh hơn IVFFlat)
CREATE INDEX idx_chunks_vector_hnsw ON document_chunks
    USING hnsw (embedding vector_cosine_ops);

-- Lọc nhanh theo chương / chủ đề khi RAG có filter
CREATE INDEX idx_chunks_document   ON document_chunks (document_id);
CREATE INDEX idx_chunks_chapter    ON document_chunks (document_id, chapter);
CREATE INDEX idx_chunks_topic      ON document_chunks (document_id, topic);

-- Chat
CREATE INDEX idx_messages_session  ON messages       (session_id);

-- Documents
CREATE INDEX idx_docs_class        ON documents      (class_id);
CREATE INDEX idx_docs_status       ON documents      (processing_status);

-- Monitoring
CREATE INDEX idx_mistake_student   ON mistake_logs   (student_id);
CREATE INDEX idx_mistake_topic     ON mistake_logs   (topic_id);

-- Feedback
CREATE INDEX idx_feedback_message  ON ai_feedbacks   (message_id);
CREATE INDEX idx_feedback_status   ON ai_feedbacks   (review_status);

-- Progress
CREATE INDEX idx_progress_date      ON student_progress (recorded_at);
CREATE INDEX idx_progress_composite ON student_progress (student_id, recorded_at);

-- =========================
-- TRIGGERS
-- =========================
CREATE TRIGGER update_users_modtime
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER update_semesters_modtime
    BEFORE UPDATE ON semesters
    FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER update_classes_modtime
    BEFORE UPDATE ON classes
    FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER update_docs_modtime
    BEFORE UPDATE ON documents
    FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER update_chats_modtime
    BEFORE UPDATE ON chat_sessions
    FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER update_messages_modtime
    BEFORE UPDATE ON messages
    FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER update_feedbacks_modtime
    BEFORE UPDATE ON ai_feedbacks
    FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER update_topics_modtime
    BEFORE UPDATE ON topics
    FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER update_ai_configs_modtime
    BEFORE UPDATE ON ai_configs
    FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();