-- 1. Prerequisites
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "vector";

-- ==========================================================
-- GROUP 1: USERS & AUTHENTICATION
-- ==========================================================

CREATE TABLE Users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    fullname VARCHAR(255),
    email VARCHAR(255) UNIQUE NOT NULL,
    role VARCHAR(20) CHECK (role IN ('admin', 'teacher', 'student')),
    is_active BOOLEAN DEFAULT true,
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    update_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE User_auth (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES Users(id) ON DELETE CASCADE,
    provider VARCHAR(50) NOT NULL, -- 'local', 'google', etc.
    provider_user_id VARCHAR(255),
    password_hash TEXT,
    provider_metadata JSONB, -- Stores OAuth tokens/profile data
    last_login TIMESTAMP WITH TIME ZONE,
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    update_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(provider, provider_user_id)
);

-- ==========================================================
-- GROUP 2: ACADEMIC STRUCTURE
-- ==========================================================

CREATE TABLE Class (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    class_name VARCHAR(100) NOT NULL,
    grade INT CHECK (grade BETWEEN 6 AND 9),
    teacher_id UUID REFERENCES Users(id),
    academic_year VARCHAR(20),
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    update_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE Class_Student (
    class_id UUID REFERENCES Class(id) ON DELETE CASCADE,
    student_id UUID REFERENCES Users(id) ON DELETE CASCADE,
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (class_id, student_id)
);

-- ==========================================================
-- GROUP 3: KNOWLEDGE & VECTOR RAG
-- ==========================================================

CREATE TABLE Knowledge_Folders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    folder_name VARCHAR(255) NOT NULL,
    grade INT,
    description TEXT,
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    update_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE Knowledge_Documents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    folder_id UUID REFERENCES Knowledge_Folders(id) ON DELETE CASCADE,
    file_name VARCHAR(255) NOT NULL,
    file_type VARCHAR(50),
    vector_namespace VARCHAR(100), -- Reference to Vector DB collection
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    update_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- For high-level math definitions used for quick AI lookup
CREATE TABLE Math_concepts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    concept_name VARCHAR(255),
    grade INT,
    content_summary TEXT, -- Stores LaTeX/Markdown definitions
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    update_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- ==========================================================
-- GROUP 4: CONVERSATION & AI MESSAGING
-- ==========================================================

CREATE TABLE Conversation (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    student_id UUID REFERENCES Users(id),
    title TEXT,
    status VARCHAR(20) DEFAULT 'active',
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    update_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE Messages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    conversation_id UUID REFERENCES Conversation(id) ON DELETE CASCADE,
    sender_role VARCHAR(20) CHECK (sender_role IN ('user', 'assistant')),
    content TEXT NOT NULL, -- LaTeX supported
    image_url TEXT, -- For OCR/Photo of math problems
    metadata JSONB, -- For symbolic solver results & error detection
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    update_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- ==========================================================
-- GROUP 5: SYSTEM LOGGING (Uni_Log)
-- ==========================================================

CREATE TABLE Uni_Log (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    table_name VARCHAR(50), -- Which table was changed?
    record_id UUID,        -- ID of the changed row
    action VARCHAR(20),    -- INSERT, UPDATE, DELETE
    changed_by UUID REFERENCES Users(id),
    old_data JSONB,        -- Data before change
    new_data JSONB,        -- Data after change
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);


--- TRIGGER WHEN EVER SOMEONE CHANGE THE DATA
CREATE OR REPLACE FUNCTION fn_audit_log()
RETURNS TRIGGER AS $$
BEGIN
    IF (TG_OP = 'INSERT') THEN
        INSERT INTO Uni_Log (table_name, record_id, action, new_data, create_at)
        VALUES (TG_TABLE_NAME, NEW.id, 'INSERT', to_jsonb(NEW), CURRENT_TIMESTAMP);
        RETURN NEW;
        
    ELSIF (TG_OP = 'UPDATE') THEN
        INSERT INTO Uni_Log (table_name, record_id, action, old_data, new_data, create_at)
        VALUES (TG_TABLE_NAME, NEW.id, 'UPDATE', to_jsonb(OLD), to_jsonb(NEW), CURRENT_TIMESTAMP);
        RETURN NEW;
        
    ELSIF (TG_OP = 'DELETE') THEN
        INSERT INTO Uni_Log (table_name, record_id, action, old_data, create_at)
        VALUES (TG_TABLE_NAME, OLD.id, 'DELETE', to_jsonb(OLD), CURRENT_TIMESTAMP);
        RETURN OLD;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- Apply to Knowledge_Documents
CREATE TRIGGER trg_audit_knowledge_docs
AFTER INSERT OR UPDATE OR DELETE ON Knowledge_Documents
FOR EACH ROW EXECUTE FUNCTION fn_audit_log();

-- Apply to Math_concepts
CREATE TRIGGER trg_audit_math_concepts
AFTER INSERT OR UPDATE OR DELETE ON Math_concepts
FOR EACH ROW EXECUTE FUNCTION fn_audit_log();

-- Apply to Users (to track role changes or deactivations)
CREATE TRIGGER trg_audit_users
AFTER INSERT OR UPDATE OR DELETE ON Users
FOR EACH ROW EXECUTE FUNCTION fn_audit_log();

---AUTOMATIC UPDATE MANAGEMENT
-- 1. Create the timestamp update function
CREATE OR REPLACE FUNCTION fn_update_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.update_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 2. Apply it to the Knowledge_Documents table
CREATE TRIGGER trg_set_timestamp_docs
BEFORE UPDATE ON Knowledge_Documents
FOR EACH ROW EXECUTE FUNCTION fn_update_timestamp();