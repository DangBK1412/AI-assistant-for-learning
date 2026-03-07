-- 1. Hàm xử lý logic ghi log
CREATE OR REPLACE FUNCTION log_table_changes()
RETURNS TRIGGER AS $$
BEGIN
    -- Lưu ý: Chúng ta dùng biến OLD và NEW của Postgres
    -- TG_OP: INSERT, UPDATE, DELETE
    -- row_to_json(...): Chuyển cả dòng dữ liệu thành JSON
    
    IF (TG_OP = 'INSERT') THEN
        INSERT INTO uni_logs (id, table_name, record_id, action, new_data, create_at)
        VALUES (
            gen_random_uuid(),
            TG_TABLE_NAME,
            NEW.id, -- Giả định bảng mục tiêu cũng dùng UUID làm ID
            TG_OP,
            row_to_json(NEW)::jsonb,
            NOW()
        );
    ELSIF (TG_OP = 'UPDATE') THEN
        INSERT INTO uni_logs (id, table_name, record_id, action, old_data, new_data, create_at)
        VALUES (
            gen_random_uuid(),
            TG_TABLE_NAME,
            NEW.id,
            TG_OP,
            row_to_json(OLD)::jsonb,
            row_to_json(NEW)::jsonb,
            NOW()
        );
    ELSIF (TG_OP = 'DELETE') THEN
        INSERT INTO uni_logs (id, table_name, record_id, action, old_data, create_at)
        VALUES (
            gen_random_uuid(),
            TG_TABLE_NAME,
            OLD.id,
            TG_OP,
            row_to_json(OLD)::jsonb,
            NOW()
        );
    END IF;

    RETURN NULL; -- Vì là AFTER trigger nên trả về NULL là đủ
END;
$$ LANGUAGE plpgsql;

-- 2. Gắn trigger vào các bảng bạn muốn theo dõi (ví dụ bảng users)
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'trg_users_audit') THEN
        CREATE TRIGGER trg_users_audit
        AFTER INSERT OR UPDATE OR DELETE ON users
        FOR EACH ROW EXECUTE FUNCTION log_table_changes();
    END IF;
END $$;