-- Kích hoạt extension hỗ trợ lưu trữ vector (Yêu cầu image pgvector)
CREATE EXTENSION IF NOT EXISTS vector;

-- 1. Function tự động cập nhật thời gian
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
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    full_name VARCHAR(100),
    role VARCHAR(20) CHECK (role IN ('admin', 'teacher', 'student')),
    email VARCHAR(100),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    refresh_token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    user_agent TEXT,
    ip_address INET,
    is_revoked BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- 2. ACADEMIC STRUCTURE
-- =========================
CREATE TABLE semesters (
    id SERIAL PRIMARY KEY,
    academic_year VARCHAR(20) NOT NULL, 
    term INTEGER NOT NULL,            
    is_active BOOLEAN DEFAULT FALSE,
    start_date TIMESTAMP,
    end_date TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE classes (
    id SERIAL PRIMARY KEY,
    class_name VARCHAR(50) NOT NULL,
    grade_level INTEGER CHECK (grade_level BETWEEN 6 AND 9),
    teacher_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    semester_id INTEGER NOT NULL REFERENCES semesters(id) ON DELETE CASCADE, 
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE class_enrollments (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id) ON DELETE CASCADE,
    enrolled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- 3. DOCUMENTS & AI KNOWLEDGE (CORE EDU-AI)
-- =========================
CREATE TABLE documents (
    id SERIAL PRIMARY KEY,
    file_name VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL,
    file_path TEXT NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    uploaded_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    class_id INTEGER REFERENCES classes(id) ON DELETE CASCADE, -- Tài liệu này dùng cho lớp nào
    grade_level INTEGER,                                       -- Khối lớp (6-9)
    processing_status VARCHAR(20) DEFAULT 'pending',           -- pending, processing, completed, failed
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- 4. KNOWLEDGE BASE & TEACHER RESOURCES
-- =========================

-- Thư viện kiến thức dùng chung (Do Admin quản lý)
CREATE TABLE knowledge_base (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content_text TEXT,
    grade_level INTEGER,
    subject_category VARCHAR(100), -- Thêm để khớp với struct
    document_id INTEGER REFERENCES documents(id) ON DELETE SET NULL, -- Liên kết tới file gốc
    admin_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Tài nguyên giáo viên tạo cho lớp học
CREATE TABLE teacher_resources (
    id SERIAL PRIMARY KEY,
    teacher_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    content_metadata JSONB, -- Lưu metadata linh hoạt (datatypes.JSON trong Go)
    document_id INTEGER REFERENCES documents(id) ON DELETE SET NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Lưu trữ các đoạn văn bản đã nhúng Vector (Dành cho Worker Python)
CREATE TABLE document_chunks (
    id SERIAL PRIMARY KEY,
    document_id INTEGER REFERENCES documents(id) ON DELETE CASCADE,
    content TEXT NOT NULL,                -- Đoạn text thô (chứa LaTeX)
    embedding VECTOR(768),                -- Khớp với model Sentence-BERT (768 chiều)
    page_number INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- 4. TOPICS & QUESTION BANK
-- =========================
CREATE TABLE topics (
    id SERIAL PRIMARY KEY,
    parent_id INTEGER REFERENCES topics(id), 
    topic_name VARCHAR(255) NOT NULL,
    grade_level INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE questions (
    id SERIAL PRIMARY KEY,
    topic_id INTEGER REFERENCES topics(id),
    content TEXT NOT NULL,               -- Đề bài (LaTeX)
    difficulty VARCHAR(20) CHECK (difficulty IN ('easy', 'medium', 'hard')),
    solution TEXT,                       -- Lời giải chi tiết
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- 5. CHAT & AI REASONING
-- =========================
CREATE TABLE chat_sessions (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id) ON DELETE SET NULL,
    title VARCHAR(255),
    session_status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE messages (
    id SERIAL PRIMARY KEY,
    session_id INTEGER REFERENCES chat_sessions(id) ON DELETE CASCADE,
    sender_role VARCHAR(20) CHECK (sender_role IN ('user', 'assistant')),
    content TEXT NOT NULL,               -- Nội dung tin nhắn
    message_type VARCHAR(20) DEFAULT 'text',
    ocr_data JSONB,                      -- Dữ liệu nếu người dùng gửi ảnh bài tập
    reasoning_steps JSONB,               -- Các bước giải toán của AI
    context_used JSONB,                  -- Danh sách chunk_id AI đã tham khảo
    rating INTEGER CHECK (rating BETWEEN 1 AND 5),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================================
-- 6. STUDENT MONITORING & PROGRESS (NEW)
-- =========================================

CREATE TABLE mistake_logs (
    id SERIAL PRIMARY KEY,
    student_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id) ON DELETE SET NULL,
    topic_id INTEGER REFERENCES topics(id) ON DELETE SET NULL,
    mistake_type VARCHAR(100), -- Loại lỗi (Logic, Tính toán, Kiến thức...)
    message_id INTEGER REFERENCES messages(id) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE student_progress (
    id SERIAL PRIMARY KEY,
    student_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    topic_id INTEGER NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
    last_interaction_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    mastery_score FLOAT DEFAULT 0.0, -- Điểm thông thạo (0.0 -> 1.0)
    total_problems_solved INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(student_id, topic_id) -- Mỗi học sinh có 1 bản ghi tiến độ cho 1 topic
);

-- =========================
-- AI FEEDBACK & QUALITY CONTROL
-- =========================
CREATE TABLE ai_feedbacks (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,     -- Người feedback
    message_id INTEGER REFERENCES messages(id) ON DELETE CASCADE, -- ID tin nhắn của AI được feedback
    
    -- Loại lỗi hoặc đánh giá
    feedback_category VARCHAR(50) CHECK (
        feedback_category IN ('error', 'inaccurate', 'other', 'correct_but_complex')
    ) NOT NULL, 
    
    rating INTEGER CHECK (rating BETWEEN 1 AND 5),               -- Đánh giá sao (1-5)
    comment TEXT,                                                -- Góp ý chi tiết từ người dùng
    
    -- Trạng thái duyệt thay đổi (Dành cho Admin/Teacher kiểm soát chất lượng AI)
    review_status VARCHAR(20) DEFAULT 'pending' CHECK (
        review_status IN ('pending', 'reviewed', 'ignored', 'applied')
    ),
    reviewer_note TEXT,                                          -- Ghi chú của người duyệt
    reviewed_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- INDEXES & TRIGGERS
-- =========================
-- Index cho Vector Search (Cực kỳ quan trọng cho hiệu năng RAG)
CREATE INDEX idx_chunks_vector_hnsw ON document_chunks 
USING hnsw (embedding vector_cosine_ops);
CREATE INDEX idx_kb_subject ON knowledge_base(subject_category);
CREATE INDEX idx_kb_grade ON knowledge_base(grade_level);
CREATE INDEX idx_tr_class ON teacher_resources(class_id);

CREATE INDEX idx_messages_session ON messages(session_id);
CREATE INDEX idx_docs_class ON documents(class_id);
CREATE INDEX idx_docs_status ON documents(processing_status);

CREATE INDEX idx_mistake_student ON mistake_logs(student_id);
CREATE INDEX idx_mistake_topic ON mistake_logs(topic_id);
CREATE INDEX idx_progress_student ON student_progress(student_id);
CREATE INDEX idx_progress_topic ON student_progress(topic_id);

CREATE INDEX idx_feedback_message ON ai_feedbacks(message_id);
CREATE INDEX idx_feedback_status ON ai_feedbacks(review_status);

-- Áp dụng trigger cập nhật thời gian
CREATE TRIGGER update_users_modtime BEFORE UPDATE ON users FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_semesters_modtime BEFORE UPDATE ON semesters FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_classes_modtime BEFORE UPDATE ON classes FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_docs_modtime BEFORE UPDATE ON documents FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_chats_modtime BEFORE UPDATE ON chat_sessions FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_messages_modtime BEFORE UPDATE ON messages FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_progress_modtime BEFORE UPDATE ON student_progress FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_feedbacks_modtime BEFORE UPDATE ON ai_feedbacks FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
