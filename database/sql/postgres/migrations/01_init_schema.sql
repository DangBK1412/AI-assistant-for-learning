-- 1. Function auto update updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- =========================
-- USERS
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

-- =========================
-- SEMESTERS
-- =========================
CREATE TABLE semesters (
    id SERIAL PRIMARY KEY,
    academic_year VARCHAR(20) NOT NULL, -- 2025-2026
    term INTEGER NOT NULL,             -- 1, 2
    is_active BOOLEAN DEFAULT FALSE,
    start_date TIMESTAMP,
    end_date TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- CLASSES
-- =========================
CREATE TABLE classes (
    id SERIAL PRIMARY KEY,
    class_name VARCHAR(50) NOT NULL,
    grade_level INTEGER CHECK (grade_level BETWEEN 6 AND 9),
    teacher_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    semester_id INTEGER NOT NULL REFERENCES semesters(id) ON DELETE CASCADE, 
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- USER SESSIONS
-- =========================
CREATE TABLE user_sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    refresh_token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    user_agent TEXT,
    ip_address INET,
    device_fingerprint VARCHAR(255),
    is_revoked BOOLEAN DEFAULT FALSE,
    last_active_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- CLASS ENROLLMENTS
-- =========================
CREATE TABLE class_enrollments (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id) ON DELETE CASCADE,
    enrolled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- DOCUMENTS (PHÙ HỢP GO MODEL)
-- =========================
CREATE TABLE documents (
    id SERIAL PRIMARY KEY,
    file_name VARCHAR(255) NOT NULL,
    file_path TEXT NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    uploaded_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- KNOWLEDGE BASES (SỬA LẠI CHO ĐÚNG GO)
-- =========================
CREATE TABLE knowledge_bases (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content_text TEXT,
    grade_level INTEGER,
    subject_category VARCHAR(100),
    document_id INTEGER REFERENCES documents(id) ON DELETE SET NULL,
    admin_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- TEACHER RESOURCES (SỬA LẠI CHO ĐÚNG GO)
-- =========================
CREATE TABLE teacher_resources (
    id SERIAL PRIMARY KEY,
    teacher_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    content_metadata JSONB,
    document_id INTEGER REFERENCES documents(id) ON DELETE SET NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- CHAT SESSIONS
-- =========================
CREATE TABLE chat_sessions (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id),
    title VARCHAR(255),
    session_status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- MESSAGES
-- =========================
CREATE TABLE messages (
    id SERIAL PRIMARY KEY,
    session_id INTEGER REFERENCES chat_sessions(id) ON DELETE CASCADE,
    sender_role VARCHAR(20) CHECK (sender_role IN ('user', 'assistant')),
    rating INTEGER CHECK (rating BETWEEN 1 AND 5),
    user_feedback TEXT,
    content TEXT NOT NULL,
    message_type VARCHAR(20) DEFAULT 'text',
    ocr_data JSONB,
    reasoning_steps JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- TOPICS
-- =========================
CREATE TABLE topics (
    id SERIAL PRIMARY KEY,
    parent_id INTEGER REFERENCES topics(id), -- Để phân cấp: Đại số -> Chương 1 -> Bài 1
    topic_name VARCHAR(255) NOT NULL,
    grade_level INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- STUDENT PROGRESS
-- =========================
CREATE TABLE student_progress (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    topic_id INTEGER REFERENCES topics(id),
    last_interaction_at TIMESTAMP,
    mastery_score FLOAT DEFAULT 0.0,
    total_problems_solved INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- MISTAKE LOGS
-- =========================
CREATE TABLE mistake_logs (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id),
    class_id INTEGER REFERENCES classes(id),
    message_id INTEGER REFERENCES messages(id),
    topic_id INTEGER REFERENCES topics(id),
    mistake_type VARCHAR(100),
    description TEXT,
    original_problem TEXT,
    suggested_correction TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- INDEXES
-- =========================
CREATE INDEX idx_sessions_refresh_token ON user_sessions(refresh_token);
CREATE INDEX idx_sessions_user_id ON user_sessions(user_id);
CREATE INDEX idx_messages_session_id ON messages(session_id);
CREATE INDEX idx_chat_sessions_student_id ON chat_sessions(student_id);
CREATE INDEX idx_classes_teacher_id ON classes(teacher_id);
CREATE INDEX idx_classes_semester_id ON classes(semester_id);
CREATE INDEX idx_enrollments_student ON class_enrollments(student_id);
CREATE INDEX idx_enrollments_class ON class_enrollments(class_id);
CREATE INDEX idx_teacher_resources_class ON teacher_resources(class_id);

-- =========================
-- TRIGGERS
-- =========================
CREATE TRIGGER update_users_modtime BEFORE UPDATE ON users FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_semesters_modtime BEFORE UPDATE ON semesters FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_classes_modtime BEFORE UPDATE ON classes FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_user_sessions_modtime BEFORE UPDATE ON user_sessions FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_enrollments_modtime BEFORE UPDATE ON class_enrollments FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_documents_modtime BEFORE UPDATE ON documents FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_kb_modtime BEFORE UPDATE ON knowledge_bases FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_resources_modtime BEFORE UPDATE ON teacher_resources FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_chats_modtime BEFORE UPDATE ON chat_sessions FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_messages_modtime BEFORE UPDATE ON messages FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_progress_modtime BEFORE UPDATE ON student_progress FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_mistakes_modtime BEFORE UPDATE ON mistake_logs FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

-- =========================
-- DEFAULT ADMIN
-- =========================
INSERT INTO users (username, password_hash, full_name, role, email, is_active)
SELECT
    'admin',
    '$2a$10$inbxpCEiiHEi.JNiH.REhOSqfZE7PdO3qq7VJ5Du0QGV8uX2d9JXW', --- password: admin123
    'System Administrator',
    'admin',
    'admin@example.com',
    TRUE
WHERE NOT EXISTS (
    SELECT 1 FROM users WHERE username = 'admin'
);

-- =========================
-- DEFAULT TEACHER
-- =========================
INSERT INTO users (username, password_hash, full_name, role, email, is_active)
SELECT
    'john_doe', 
    '$2a$10$inbxpCEiiHEi.JNiH.REhOSqfZE7PdO3qq7VJ5Du0QGV8uX2d9JXW', --- password mặc định: admin123
    'John Doe',
    'teacher',
    'john_doe@example.com',
    TRUE
WHERE NOT EXISTS (
    SELECT 1 FROM users WHERE username = 'teacher'
);

INSERT INTO topics (id, topic_name, grade_level) VALUES (1, 'Chủ đề Test', 9);