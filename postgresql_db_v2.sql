-- 1. Khởi tạo Function để tự động cập nhật updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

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