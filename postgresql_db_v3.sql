-- 1. Khởi tạo Function để tự động cập nhật updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- v2 database

-- Bảng Users: Lưu thông tin định danh (Admin, Teacher, Student)
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    full_name VARCHAR(100),
    role VARCHAR(20) CHECK (role IN ('admin', 'teacher', 'student')),
    email VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng Classes: Lưu thông tin lớp học do giáo viên quản lý
CREATE TABLE classes (
    id SERIAL PRIMARY KEY,
    class_name VARCHAR(50) NOT NULL,
    grade_level INTEGER CHECK (grade_level BETWEEN 6 AND 9),
    teacher_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    academic_year VARCHAR(20),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng User_Sessions: Quản lý phiên đăng nhập, Refresh Token và Thiết bị
CREATE TABLE user_sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    
    -- Token dùng để lấy Access Token mới (cần đánh index để tìm nhanh)
    refresh_token VARCHAR(255) UNIQUE NOT NULL, 
    
    -- Thời điểm token này sẽ hết hạn
    expires_at TIMESTAMP NOT NULL,
    
    -- Thông tin thiết bị (User-Agent string thô từ trình duyệt)
    user_agent TEXT, 
    
    -- IP của người dùng (hỗ trợ bảo mật/chặn IP lạ)
    ip_address INET,
    
    -- MỞ RỘNG SAU NÀY:
    -- Định danh thiết bị duy nhất (ví dụ: hash từ canvas fingerprinting hoặc device UUID từ mobile app)
    device_fingerprint VARCHAR(255), 
    
    -- Trạng thái: Nếu bị thu hồi (logout thủ công hoặc phát hiện bất thường)
    is_revoked BOOLEAN DEFAULT FALSE,
    
    -- Thời điểm tương tác cuối cùng (để thống kê)
    last_active_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng Class_Enrollments: Liên kết học sinh vào lớp (Mối quan hệ N-N)
CREATE TABLE class_enrollments (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id) ON DELETE CASCADE,
    enrolled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng Knowledge_Bases: Dữ liệu SGK chuẩn do Admin quản lý
CREATE TABLE knowledge_bases (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content_text TEXT, -- Dữ liệu thô để AI truy xuất (RAG)
    vector_id VARCHAR(100), -- ID liên kết tới Vector Database nếu có
    grade_level INTEGER,
    subject_category VARCHAR(100), -- Ví dụ: Đại số, Hình học
    source_url TEXT, -- Link file gốc (PDF)
    admin_id INTEGER REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng Teacher_Resources: Tài liệu tùy chỉnh (phiếu bài tập, đề thi) của từng giáo viên
CREATE TABLE teacher_resources (
    id SERIAL PRIMARY KEY,
    teacher_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id) ON DELETE CASCADE,
    title VARCHAR(255),
    content_metadata JSONB, -- Lưu trữ thông tin về nội dung bài tập
    file_path TEXT,
    is_active BOOLEAN DEFAULT TRUE, -- Giáo viên có thể tắt/bật tài liệu này cho AI học
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng Chat_Sessions: Quản lý các phiên hội thoại
CREATE TABLE chat_sessions (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    class_id INTEGER REFERENCES classes(id),
    title VARCHAR(255), -- Tên phiên chat (VD: Giải phương trình bậc 2)
    session_status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng Messages: Chi tiết từng tin nhắn trong phiên chat
CREATE TABLE messages (
    id SERIAL PRIMARY KEY,
    session_id INTEGER REFERENCES chat_sessions(id) ON DELETE CASCADE,
    sender_role VARCHAR(20) CHECK (sender_role IN ('user', 'assistant')),
    content TEXT NOT NULL,
    message_type VARCHAR(20) DEFAULT 'text', -- text, image_url, formula
    ocr_data JSONB, -- Lưu kết quả nhận diện nếu người dùng gửi ảnh
    reasoning_steps JSONB, -- Lưu các bước giải trung gian của AI (tư duy sư phạm)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng Student_Progress: Theo dõi mức độ nắm vững từng chủ đề
CREATE TABLE student_progress (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    topic_name VARCHAR(100), -- Ví dụ: Định lý Thales
    mastery_score FLOAT DEFAULT 0.0, -- Điểm đánh giá năng lực (0-1)
    total_problems_solved INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bảng Mistake_Logs: Ghi lại các lỗi sai phổ biến để giáo viên can thiệp
CREATE TABLE mistake_logs (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES users(id),
    class_id INTEGER REFERENCES classes(id),
    mistake_type VARCHAR(100), -- Ví dụ: Sai dấu, Sai công thức
    description TEXT,
    original_problem TEXT,
    suggested_correction TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Thêm Index để tối ưu tốc độ tìm kiếm token (quan trọng vì API gọi liên tục)
CREATE INDEX idx_sessions_refresh_token ON user_sessions(refresh_token);
CREATE INDEX idx_sessions_user_id ON user_sessions(user_id);

-- Gắn Trigger tự động cập nhật updated_at (tận dụng function đã có ở phần 1)
CREATE TRIGGER update_user_sessions_modtime 
BEFORE UPDATE ON user_sessions 
FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
-- Áp dụng Trigger tự động cập nhật thời gian cho toàn bộ các bảng còn lại
CREATE TRIGGER update_users_modtime BEFORE UPDATE ON users FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_classes_modtime BEFORE UPDATE ON classes FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_enrollments_modtime BEFORE UPDATE ON class_enrollments FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_kb_modtime BEFORE UPDATE ON knowledge_bases FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_resources_modtime BEFORE UPDATE ON teacher_resources FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_chats_modtime BEFORE UPDATE ON chat_sessions FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_messages_modtime BEFORE UPDATE ON messages FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_progress_modtime BEFORE UPDATE ON student_progress FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();
CREATE TRIGGER update_mistakes_modtime BEFORE UPDATE ON mistake_logs FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

CREATE INDEX idx_messages_session_id ON messages(session_id);
CREATE INDEX idx_chat_sessions_student_id ON chat_sessions(student_id);
CREATE INDEX idx_classes_teacher_id ON classes(teacher_id);
CREATE INDEX idx_enrollments_student ON class_enrollments(student_id);
CREATE INDEX idx_enrollments_class ON class_enrollments(class_id);
CREATE INDEX idx_teacher_resources_class ON teacher_resources(class_id);

INSERT INTO users (username, password_hash, full_name, role, email)
SELECT
    'admin',
    '$2a$10$inbxpCEiiHEi.JNiH.REhOSqfZE7PdO3qq7VJ5Du0QGV8uX2d9JXW', -- Mật khẩu "admin123" đã được hash bằng bcrypt
    'System Administrator',
    'admin',
    'admin@example.com'
WHERE NOT EXISTS (
    SELECT 1 FROM users WHERE username = 'admin'
);