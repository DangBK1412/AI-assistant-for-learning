-- 1. Function auto update updated_at (Giữ nguyên)
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- ==========================================================
-- PHẦN 1: HỆ THỐNG CORE RBAC (Bổ sung mới)
-- ==========================================================

-- Bảng lưu tên các Vai trò
CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL, -- admin, teacher, student
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng lưu tên các Quyền cụ thể (Dùng để check ở Backend/Frontend)
CREATE TABLE permissions (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL, -- chat, view_class, manage_system, view_doc
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng nối Role - Permission (Một Role có nhiều quyền)
CREATE TABLE role_permissions (
    role_id INTEGER REFERENCES roles(id) ON DELETE CASCADE,
    permission_id INTEGER REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- ==========================================================
-- PHẦN 2: QUẢN LÝ NGƯỜI DÙNG & PHIÊN
-- ==========================================================

-- USERS (Đã bỏ cột role cũ, dùng bảng user_roles để thay thế)
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    full_name VARCHAR(100),
    email VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng nối User - Role (Một User có thể có 1 hoặc nhiều Role)
CREATE TABLE user_roles (
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    role_id INTEGER REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

-- USER SESSIONS (Giữ nguyên)
CREATE TABLE user_sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    refresh_token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    user_agent TEXT,
    ip_address INET,
    is_revoked BOOLEAN DEFAULT FALSE,
    last_active_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ==========================================================
-- PHẦN 3: QUẢN LÝ HỌC TẬP (Lớp, Tài liệu, Chat)
-- ==========================================================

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
    enrolled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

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

-- Knowledge Base (Dùng cho RAG/AI của bạn)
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

-- Tài nguyên của giáo viên gán cho lớp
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

-- ==========================================================
-- PHẦN 4: HỆ THỐNG CHAT & THEO DÕI TIẾN ĐỘ (AI Assistant)
-- ==========================================================

CREATE TABLE chat_sessions (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id),
    title VARCHAR(255),
    session_status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE messages (
    id SERIAL PRIMARY KEY,
    session_id INTEGER REFERENCES chat_sessions(id) ON DELETE CASCADE,
    sender_role VARCHAR(20) CHECK (sender_role IN ('user', 'assistant')),
    content TEXT NOT NULL,
    ocr_data JSONB,
    reasoning_steps JSONB, -- Lưu log suy luận của AI
    rating INTEGER CHECK (rating BETWEEN 1 AND 5),
    user_feedback TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE topics (
    id SERIAL PRIMARY KEY,
    parent_id INTEGER REFERENCES topics(id),
    topic_name VARCHAR(255) NOT NULL,
    grade_level INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE student_progress (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    topic_id INTEGER REFERENCES topics(id),
    mastery_score FLOAT DEFAULT 0.0,
    total_problems_solved INTEGER DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ==========================================================
-- PHẦN 5: DỮ LIỆU MẪU (SEED DATA) & RBAC CONFIG
-- ==========================================================

-- 1. Thêm Quyền
INSERT INTO permissions (name, description) VALUES 
('chat', 'Quyền được chat với AI Assistant'),
('view_document', 'Quyền xem tài liệu học tập'),
('view_class', 'Quyền xem danh sách lớp học'),
('manage_user', 'Quyền quản lý người dùng (Admin)'),
('manage_system', 'Quyền cấu hình hệ thống (Admin)');

-- 2. Thêm Role
INSERT INTO roles (name) VALUES ('admin'), ('teacher'), ('student');

-- 3. Gán quyền cho từng Role (Theo yêu cầu của bạn)
-- Student: chỉ chat
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = 'student' AND p.name IN ('chat');

-- Teacher: chat, xem tài liệu, xem lớp
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = 'teacher' AND p.name IN ('chat', 'view_document', 'view_class');

-- Admin: full quyền
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = 'admin';

-- 4. Tạo User mẫu & Gán Role
INSERT INTO users (id, username, password_hash, full_name, email) VALUES 
(1, 'admin_user', '$2a$10$inbxpCEiiHEi.JNiH.REhOSqfZE7PdO3qq7VJ5Du0QGV8uX2d9JXW', 'Hệ Thống Admin', 'admin@test.com'),
(2, 'teacher_user', '$2a$10$inbxpCEiiHEi.JNiH.REhOSqfZE7PdO3qq7VJ5Du0QGV8uX2d9JXW', 'Giáo Viên A', 'teacher@test.com'),
(3, 'student_user', '$2a$10$inbxpCEiiHEi.JNiH.REhOSqfZE7PdO3qq7VJ5Du0QGV8uX2d9JXW', 'Học Sinh B', 'student@test.com');

INSERT INTO user_roles (user_id, role_id) VALUES 
(1, (SELECT id FROM roles WHERE name = 'admin')),
(2, (SELECT id FROM roles WHERE name = 'teacher')),
(3, (SELECT id FROM roles WHERE name = 'student'));

-- ==========================================================
-- PHẦN 6: TRIGGERS & INDEXES (Giữ nguyên tối ưu)
-- ==========================================================

-- Thêm trigger cho tất cả các bảng (lặp lại tương tự như code cũ của bạn...)
CREATE TRIGGER update_users_modtime BEFORE UPDATE ON users FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_roles_modtime BEFORE UPDATE ON roles FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
-- (Tiếp tục gán trigger cho các bảng còn lại)

CREATE INDEX idx_user_roles_user ON user_roles(user_id);
CREATE INDEX idx_role_permissions_role ON role_permissions(role_id);