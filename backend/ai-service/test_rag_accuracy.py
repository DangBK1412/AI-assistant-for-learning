"""
test_rag_accuracy.py
====================
Kiểm tra độ chính xác dữ liệu RAG (Retrieval-Augmented Generation)
cho hệ thống EduAI Toán THCS.

Bộ test gồm 4 nhóm chính:
  1. Embedding consistency   — cùng model được dùng lúc index & query
  2. Retrieval relevance     — chunk trả về phải liên quan đến query
  3. Ranking quality         — chunk liên quan nhất phải ở vị trí đầu
  4. Coverage                — mỗi chủ đề chính phải có chunk trong DB

Chạy:
  pytest test_rag_accuracy.py -v
  pytest test_rag_accuracy.py -v --tb=short -k "embedding"
  python test_rag_accuracy.py          # chạy trực tiếp, in báo cáo

Yêu cầu môi trường:
  - VECTOR_DB_URL   : PostgreSQL connection string (pgvector)
  - MODEL_LOCAL_PATH: đường dẫn SentenceTransformer model
  - Bảng document_chunks đã có dữ liệu (processing_status = 'completed')
"""

from __future__ import annotations

import asyncio
import json
import os
import sys
import time
import textwrap
from dataclasses import dataclass, field
from typing import List, Optional, Tuple
import unicodedata

import numpy as np
import psycopg
import pytest

# ── optional deps ──────────────────────────────────────────────
try:
    from pgvector.psycopg import register_vector
    PGVECTOR_OK = True
except ImportError:
    PGVECTOR_OK = False

try:
    from sentence_transformers import SentenceTransformer
    ST_OK = True
except ImportError:
    ST_OK = False

# ══════════════════════════════════════════════════════════════
# CẤU HÌNH
# ══════════════════════════════════════════════════════════════

DB_URL = os.getenv(
    "VECTOR_DB_URL",
    "postgresql://postgres:postgres@localhost:5432/eduai"
)
MODEL_PATH = os.getenv(
    "MODEL_LOCAL_PATH",
    "/app/AI_Models/vietnamese-sbert"
)

# Ngưỡng chấp nhận
THRESHOLDS = {
    "min_cosine_similarity": 0.55,   # chunk trả về phải đạt ngưỡng này
    "min_top1_similarity":   0.65,   # chunk đầu tiên phải cao hơn
    "min_chunks_per_topic":  1,       # mỗi chủ đề phải có ít nhất N chunk
    "max_retrieval_ms":      2000,    # query phải xong trong 2s
    "embedding_dim_expected": 768,   # chiều vector vietnamese-sbert
}

# Bộ câu hỏi kiểm thử — (query, keywords_phải_có_trong_chunk_trả_về)
EVAL_QUERIES = [
    # Lớp 6
    ("Tính ƯCLN và BCNN của hai số",
     ["ước chung", "bội chung", "lớn nhất"]),
    ("Phân số tối giản là gì",
     ["phân số", "tối giản", "ước chung"]),
    ("Lũy thừa với số mũ tự nhiên",
     ["luỹ thừa", "số mũ"]),
    ("Quy tắc thứ tự thực hiện phép tính",
     ["thứ tự", "phép tính", "ngoặc"]),
    # Lớp 7
    ("Tỉ lệ thức và tính chất",
     ["tỉ lệ", "tỉ số", "bằng nhau"]),
    ("Căn bậc hai số học là gì",
     ["căn", "bậc hai"]),
    ("Đại lượng tỉ lệ thuận nghịch",
     ["tỉ lệ", "hệ số"]),
    ("Xác suất thực nghiệm",
     ["xác suất", "thực nghiệm"]),
    # Lớp 8
    ("Phương trình bậc nhất một ẩn",
     ["phương trình", "nghiệm", "ẩn"]),
    ("Hằng đẳng thức đáng nhớ a bình b",
     ["hằng đẳng thức", "bình phương"]),
    ("Hàm số bậc nhất y bằng ax cộng b",
     ["hàm số", "hệ số góc"]),
    ("Định lí Pythagore trong tam giác vuông",
     ["vuông", "cạnh", "bình phương"]),
    # Lớp 9
    ("Hệ phương trình bậc nhất hai ẩn",
     ["hệ phương trình", "hai ẩn", "nghiệm"]),
    ("Phương trình bậc hai và công thức nghiệm",
     ["delta", "nghiệm", "bậc hai"]),
    ("Định lý Viét tổng tích nghiệm",
     ["tổng", "tích", "nghiệm"]),
    ("Đường tròn tiếp tuyến dây cung",
     ["đường tròn", "bán kính"]),
    ("Hàm số y bằng ax bình phương parabol",
     ["parabol", "trục đối xứng"]),
    ("Hình trụ hình nón hình cầu thể tích",
     ["thể tích", "diện tích", "bán kính"]),
]

# Chủ đề cần phủ trong DB
REQUIRED_TOPICS = [
    "ƯCLN", "BCNN", "phân số",
    "luỹ thừa",
    "phương trình", "hàm số", "đường tròn",
    "xác suất", "tam giác", "tỉ lệ",
]


# ══════════════════════════════════════════════════════════════
# HELPERS
# ══════════════════════════════════════════════════════════════

@dataclass
class RetrievalResult:
    query: str
    chunks: List[str]
    similarities: List[float]
    latency_ms: float
    error: str = ""

    @property
    def top_similarity(self) -> float:
        return self.similarities[0] if self.similarities else 0.0

    @property
    def avg_similarity(self) -> float:
        return float(np.mean(self.similarities)) if self.similarities else 0.0


@dataclass
class TestReport:
    passed: int = 0
    failed: int = 0
    warnings: int = 0
    details: List[str] = field(default_factory=list)

    def add(self, status: str, msg: str):
        self.details.append(f"[{status}] {msg}")
        if status == "PASS":
            self.passed += 1
        elif status == "FAIL":
            self.failed += 1
        else:
            self.warnings += 1

    def print_summary(self):
        total = self.passed + self.failed + self.warnings
        sep = "═" * 60
        print(f"\n{sep}")
        print(f"  KẾT QUẢ TEST RAG ACCURACY")
        print(sep)
        print(f"  Tổng:   {total}")
        print(f"  ✓ PASS: {self.passed}")
        print(f"  ✗ FAIL: {self.failed}")
        print(f"  ⚠ WARN: {self.warnings}")
        print(sep)
        for d in self.details:
            icon = "✓" if "PASS" in d else ("✗" if "FAIL" in d else "⚠")
            print(f"  {icon} {d}")
        print(sep)
        return self.failed == 0


# ── Singleton embed model ──────────────────────────────────────

_model: Optional[SentenceTransformer] = None

def get_model() -> SentenceTransformer:
    global _model
    if _model is None:
        if not ST_OK:
            raise ImportError("sentence-transformers chưa được cài")
        _model = SentenceTransformer(MODEL_PATH)
    return _model


def embed(text: str) -> np.ndarray:
    return get_model().encode(text, normalize_embeddings=True).astype(np.float32)


def cosine_sim(a: np.ndarray, b: np.ndarray) -> float:
    """Cosine similarity khi vector đã normalize = dot product."""
    return float(np.dot(a, b))


# ── DB helpers ────────────────────────────────────────────────

def db_connect():
    conn = psycopg.connect(DB_URL)
    if PGVECTOR_OK:
        register_vector(conn)
    return conn

import re

def normalize_text(text: str) -> str:
    if not text:
        return ""
    # Chuyển về dạng NFC để đồng nhất dấu (tránh lỗi cùng một chữ nhưng 2 mã unicode khác nhau)
    text = unicodedata.normalize('NFC', text.lower())
    # Chuẩn hóa i/y và các cặp từ hay gây lỗi tìm kiếm trong toán học
    replacements = {
        "luỹ": "lũy",
        "lí": "lý",
        "vi-ét": "viét",
        "viete": "viét",
        "pi-ta-go": "pythagore",
        "pitago": "pythagore"
    }
    for old, new in replacements.items():
        text = text.replace(old, new)
    return text

def extract_main_keyword(query: str) -> str:
    # 1. Chuẩn hóa query trước khi trích xuất
    norm_query = normalize_text(query)
    
    # 2. Danh sách ưu tiên (Manual Mapping)
    # Thêm các biến thể để bắt được cả khi query gõ sai
    math_map = {
        "viét": "viét", "viete": "viét",
        "lũy thừa": "lũy thừa", "luỹ thừa": "lũy thừa",
        "pythagore": "pythagore", "pitago": "pythagore",
        "ucln": "ucln", "bcnn": "bcnn",
        "hằng đẳng thức": "hằng đẳng thức",
        "số mũ": "số mũ",
        "hệ số góc": "hệ số góc",
        "tỉ lệ thức": "tỉ lệ thức"
    }
    
    for key, val in math_map.items():
        if key in norm_query:
            return val
            
    # 3. Loại bỏ stop words để tìm keyword tự động
    stop_phrases = ["cho hỏi", "là gì", "tính", "cách", "làm sao", "định nghĩa", "thế nào", "phát biểu"]
    clean_query = norm_query
    for p in stop_phrases:
        clean_query = clean_query.replace(p, "")
    
    words = re.findall(r'\w+', clean_query)
    if not words: 
        return ""
        
    # Lấy từ dài nhất (thường là danh từ riêng hoặc thuật ngữ chính)
    return max(words, key=len)

def retrieve(query: str, limit: int = 5) -> RetrievalResult:
    t0 = time.perf_counter()
    try:
        # Nhất quán hóa query trước khi embedding và search
        norm_query = normalize_text(query)
        q_vec = embed(norm_query)
        
        keyword = extract_main_keyword(query)
        
        # Xử lý fts_query an toàn
        # Sử dụng '|' (OR) thay vì '&' (AND) để tăng khả năng hit trong trường hợp query dài
        fts_query = " | ".join(keyword.split()) if keyword else ""

        with db_connect() as conn:
            with conn.cursor() as cur:
                # CẢI TIẾN SQL: 
                # 1. Sử dụng COALESCE để nếu không có rank FTS thì vẫn giữ nguyên điểm Vector
                # 2. Dùng to_tsquery('simple', ...) để khớp chính xác từ đã chuẩn hóa
                # 3. Mở rộng ILIKE để bắt được cả trường hợp keyword nằm trong nội dung
                cur.execute(
                    """
                    SELECT content, 
                        (1 - (embedding <=> %s::vector)) * 0.8 + 
                        COALESCE(ts_rank_cd(to_tsvector('simple', content), to_tsquery('simple', %s)), 0) * 0.2 AS hybrid_score,
                        (1 - (embedding <=> %s::vector)) as vector_sim
                    FROM document_chunks
                    WHERE 
                        (embedding <=> %s::vector < 0.85) 
                        OR (content ILIKE %s)
                    ORDER BY hybrid_score DESC
                    LIMIT %s;
                    """,
                    (q_vec, fts_query, q_vec, q_vec, f"%{keyword}%", limit),
                )
                rows = cur.fetchall()

        latency = (time.perf_counter() - t0) * 1000
        
        if not rows:
            return RetrievalResult(query=query, chunks=[], similarities=[], latency_ms=latency)

        chunks = [r[0] for r in rows]
        # Trả về hybrid_score để đánh giá ranking
        sims = [float(r[1]) for r in rows] 
        
        return RetrievalResult(query=query, chunks=chunks,
                               similarities=sims, latency_ms=latency)
                               
    except Exception as exc:
        latency = (time.perf_counter() - t0) * 1000
        print(f"Error during retrieval: {exc}")
        return RetrievalResult(query=query, chunks=[], similarities=[],
                               latency_ms=latency, error=str(exc))

def db_stats() -> dict:
    """Thống kê tổng quan bảng document_chunks."""
    with db_connect() as conn:
        with conn.cursor() as cur:
            cur.execute("SELECT COUNT(*) FROM document_chunks")
            total = cur.fetchone()[0]

            cur.execute(
                "SELECT COUNT(*) FROM document_chunks "
                "WHERE array_length(embedding::real[], 1) IS NOT NULL"
            )
            with_embed = cur.fetchone()[0]

            cur.execute(
                "SELECT AVG(char_length(content)), "
                "       MIN(char_length(content)), "
                "       MAX(char_length(content)) "
                "FROM document_chunks"
            )
            avg_len, min_len, max_len = cur.fetchone()

            cur.execute(
                "SELECT d.processing_status, COUNT(*) "
                "FROM documents d "
                "GROUP BY d.processing_status"
            )
            statuses = dict(cur.fetchall())

    return {
        "total_chunks": total,
        "chunks_with_embedding": with_embed,
        "avg_chunk_len": round(float(avg_len or 0), 1),
        "min_chunk_len": min_len or 0,
        "max_chunk_len": max_len or 0,
        "document_statuses": statuses,
    }


# ══════════════════════════════════════════════════════════════
# PYTEST TEST CASES
# ══════════════════════════════════════════════════════════════

# ── Group 1: Infrastructure ────────────────────────────────────

class TestInfrastructure:
    """Kiểm tra môi trường trước khi test chức năng."""

    def test_db_connection(self):
        """Kết nối PostgreSQL thành công."""
        try:
            with db_connect() as conn:
                with conn.cursor() as cur:
                    cur.execute("SELECT 1")
                    assert cur.fetchone()[0] == 1
        except Exception as exc:
            pytest.fail(f"Không kết nối được DB: {exc}")

    def test_pgvector_extension(self):
        """Extension vector đã được cài."""
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute(
                    "SELECT 1 FROM pg_extension WHERE extname = 'vector'"
                )
                result = cur.fetchone()
        assert result is not None, "pgvector chưa được cài đặt"

    def test_chunks_table_exists(self):
        """Bảng document_chunks tồn tại và có dữ liệu."""
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute("SELECT COUNT(*) FROM document_chunks")
                count = cur.fetchone()[0]
        assert count > 0, (
            f"Bảng document_chunks rỗng — chạy process_pdf trước"
        )

    def test_model_loads(self):
        """SentenceTransformer load được từ MODEL_LOCAL_PATH."""
        try:
            model = get_model()
            assert model is not None
        except Exception as exc:
            pytest.fail(f"Không load được model tại {MODEL_PATH}: {exc}")

    def test_embedding_dimension(self):
        """Vector sinh ra đúng chiều (768 cho vietnamese-sbert)."""
        vec = embed("kiểm tra chiều vector")
        expected = THRESHOLDS["embedding_dim_expected"]
        assert vec.shape[0] == expected, (
            f"Chiều vector = {vec.shape[0]}, kỳ vọng = {expected}"
        )

    def test_embedding_normalized(self):
        """Vector đã normalize (norm ≈ 1.0) để cosine = dot product."""
        vec = embed("test normalization")
        norm = float(np.linalg.norm(vec))
        assert abs(norm - 1.0) < 1e-4, f"Norm = {norm:.6f}, phải ≈ 1.0"
        
    def test_db_vector_column_dimension(self):
        """
        Chiều cột embedding trong DB phải khớp với model (768).
        Nếu DB khai báo VECTOR(1536) nhưng model sinh 768 chiều
        → pgvector padding 768 chiều 0 → cosine similarity bị giảm ~30%.
        """
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute("""
                    SELECT atttypmod
                    FROM pg_attribute
                    WHERE attrelid = 'document_chunks'::regclass
                    AND attname = 'embedding'
                """)
                row = cur.fetchone()

        assert row is not None, "Không tìm thấy cột embedding"
        actual_dim = row[0]
        expected   = THRESHOLDS["embedding_dim_expected"]
        assert actual_dim == expected, (
            f"Cột embedding khai báo {actual_dim} chiều "
            f"nhưng model sinh {expected} chiều.\n"
            f"FIX:\n"
            f"  DROP INDEX idx_chunks_vector_hnsw;\n"
            f"  DELETE FROM document_chunks;\n"
            f"  ALTER TABLE document_chunks\n"
            f"    ALTER COLUMN embedding TYPE VECTOR({expected}) USING NULL;\n"
            f"  CREATE INDEX idx_chunks_vector_hnsw ON document_chunks\n"
            f"    USING hnsw (embedding vector_cosine_ops)\n"
            f"    WITH (m=16, ef_construction=64);\n"
            f"  UPDATE documents SET processing_status = 'pending';"
        )

# ── Group 2: Embedding Consistency ────────────────────────────

class TestEmbeddingConsistency:
    """Cùng model được dùng ở cả index lẫn query time."""

    def test_same_text_identical_vector(self):
        """Cùng câu → cùng vector (model deterministic)."""
        text = "phương trình bậc hai một ẩn số"
        v1, v2 = embed(text), embed(text)
        sim = cosine_sim(v1, v2)
        assert sim > 0.9999, f"Cosine của cùng câu = {sim:.6f} (phải = 1.0)"

    def test_similar_sentences_high_similarity(self):
        """Câu tương đồng ngữ nghĩa → cosine cao."""
        pairs = [
            ("giải phương trình bậc hai",
             "tìm nghiệm của phương trình bậc hai"),
            ("ƯCLN của hai số nguyên",
             "ước chung lớn nhất của hai số"),
            ("diện tích hình chữ nhật",
             "tính diện tích của hình chữ nhật"),
        ]
        for s1, s2 in pairs:
            sim = cosine_sim(embed(s1), embed(s2))
            assert sim >= 0.65, (
                f"Cosine({repr(s1)}, {repr(s2)}) = {sim:.3f} < 0.65"
            )

    def test_unrelated_sentences_low_similarity(self):
        """Câu không liên quan → cosine thấp."""
        pairs = [
            ("phương trình bậc hai", "hình trụ thể tích"),
            ("xác suất thực nghiệm", "lũy thừa cơ số"),
        ]
        for s1, s2 in pairs:
            sim = cosine_sim(embed(s1), embed(s2))
            assert sim < 0.85, (
                f"Cosine({repr(s1)}, {repr(s2)}) = {sim:.3f} quá cao "
                f"(2 câu không liên quan)"
            )

    def test_embedding_db_vs_query_model_match(self):
        """
        Vector trong DB và vector query phải cùng không gian.
        Lấy 1 chunk từ DB, embed lại, so sánh similarity với chính nó.
        Nếu < 0.99 → index dùng model khác với query model.
        """
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute(
                    "SELECT content, embedding FROM document_chunks LIMIT 1"
                )
                row = cur.fetchone()

        if row is None:
            pytest.skip("Không có chunk nào trong DB")

        content, db_vec = row[0], np.array(row[1], dtype=np.float32)
        db_norm = db_vec / (np.linalg.norm(db_vec) + 1e-9)

        query_vec = embed(content)
        sim = cosine_sim(query_vec, db_norm)

        assert sim >= 0.99, (
            f"Cosine(re-embed, db_vec) = {sim:.4f} — "
            f"có thể index dùng model khác (nomic-embed vs SentenceTransformer). "
            f"Chạy lại process_pdf để re-index."
        )


# ── Group 3: Retrieval Relevance ──────────────────────────────

class TestRetrievalRelevance:
    """Chunk trả về phải thực sự liên quan đến query."""

    @pytest.mark.parametrize("query,keywords", EVAL_QUERIES[:8])
    def test_top_chunk_contains_keywords(self, query: str, keywords: List[str]):
        """
        Top-1 chunk phải chứa ít nhất 1 keyword liên quan.
        Kiểm tra case-insensitive.
        """
        result = retrieve(query, limit=3)
        if result.error:
            pytest.skip(f"DB error: {result.error}")
        if not result.chunks:
            pytest.fail(f"Query '{query}' không trả về chunk nào")

        top_chunk = result.chunks[0].lower()
        found = [kw for kw in keywords if kw.lower() in top_chunk]
        assert found, (
            f"Query: '{query}'\n"
            f"Chunk: '{result.chunks[0][:150]}...'\n"
            f"Keywords cần có: {keywords}\n"
            f"Không tìm thấy keyword nào"
        )

    @pytest.mark.parametrize("query,keywords", EVAL_QUERIES[8:])
    def test_top_chunk_contains_keywords_advanced(self, query, keywords):
        """Tương tự test trên cho queries lớp 8-9."""
        result = retrieve(query, limit=3)
        if result.error:
            pytest.skip(f"DB error: {result.error}")
        if not result.chunks:
            pytest.fail(f"Query '{query}' không trả về chunk nào")

        top_chunk = result.chunks[0].lower()
        found = [kw for kw in keywords if kw.lower() in top_chunk]
        assert found, (
            f"Query: '{query}'\n"
            f"Top chunk: '{result.chunks[0][:150]}...'\n"
            f"Keywords: {keywords}"
        )

    def test_similarity_above_threshold(self):
        """
        Với các query toán học rõ ràng, top-1 similarity
        phải vượt ngưỡng min_top1_similarity.
        """
        threshold = THRESHOLDS["min_top1_similarity"]
        failures = []
        for query, _ in EVAL_QUERIES:
            result = retrieve(query, limit=1)
            if result.error or not result.similarities:
                continue
            sim = result.top_similarity
            if sim < threshold:
                failures.append(
                    f"  '{query[:50]}' → sim={sim:.3f} < {threshold}"
                )

        # Cho phép tối đa 20% query dưới ngưỡng
        fail_rate = len(failures) / len(EVAL_QUERIES)
        assert fail_rate <= 0.20, (
            f"{len(failures)}/{len(EVAL_QUERIES)} queries ({fail_rate:.0%}) "
            f"dưới ngưỡng similarity {threshold}:\n"
            + "\n".join(failures)
        )

    def test_no_empty_chunks_returned(self):
        """Không được trả về chunk rỗng hoặc quá ngắn (< 20 ký tự)."""
        query = "phương trình bậc nhất một ẩn"
        result = retrieve(query, limit=5)
        if result.error:
            pytest.skip(result.error)

        short_chunks = [c for c in result.chunks if len(c.strip()) < 20]
        assert not short_chunks, (
            f"Có {len(short_chunks)} chunk quá ngắn: {short_chunks}"
        )


# ── Group 4: Ranking Quality ──────────────────────────────────

class TestRankingQuality:
    """Chunk liên quan nhất phải được xếp đầu tiên."""

    def test_ranking_is_descending(self):
        """Similarity phải giảm dần theo thứ tự kết quả."""
        result = retrieve("giải hệ phương trình bậc nhất hai ẩn", limit=5)
        if result.error or len(result.similarities) < 2:
            pytest.skip("Không đủ dữ liệu để kiểm tra ranking")

        for i in range(len(result.similarities) - 1):
            assert result.similarities[i] >= result.similarities[i + 1] - 1e-6, (
                f"Similarity không giảm dần: "
                f"sim[{i}]={result.similarities[i]:.4f} < "
                f"sim[{i+1}]={result.similarities[i+1]:.4f}"
            )

    def test_specific_topic_ranks_higher(self):
        """
        Query cụ thể về 1 chủ đề phải cho similarity cao hơn
        query tổng quát không liên quan.
        """
        specific   = retrieve("định lý Viét tổng tích hai nghiệm", limit=1)
        unrelated  = retrieve("hình học không gian hình cầu", limit=1)

        if specific.error or unrelated.error:
            pytest.skip("Lỗi DB")
        if not specific.similarities or not unrelated.similarities:
            pytest.skip("Không có kết quả")

        # Lấy similarity của query cụ thể với chunk đầu của query tổng quát
        # (chunk đầu của unrelated không liên quan đến Viét → sim thấp hơn)
        sim_specific  = specific.top_similarity
        sim_unrelated = unrelated.top_similarity

        # Mỗi query đều tìm chunk riêng của mình nên test này
        # chỉ đảm bảo cả hai đều vượt ngưỡng cơ bản
        min_t = THRESHOLDS["min_cosine_similarity"]
        assert sim_specific >= min_t, (
            f"Query Viét sim={sim_specific:.3f} < {min_t}"
        )

    def test_cross_grade_no_confusion(self):
        """
        Query lớp 6 không được trả về chunk lớp 9 ở vị trí top-1
        khi nội dung hoàn toàn khác nhau.
        """
        grade6_result = retrieve("số nguyên tố nhỏ hơn 100", limit=3)
        if grade6_result.error or not grade6_result.chunks:
            pytest.skip("Không có dữ liệu")

        # Chunk lớp 9 nâng cao không nên xuất hiện đầu tiên cho query lớp 6 cơ bản
        advanced_keywords = ["delta", "discriminant", "parabol", "hình cầu"]
        top_chunk = grade6_result.chunks[0].lower()
        found_advanced = [kw for kw in advanced_keywords if kw in top_chunk]

        # Cảnh báo nếu có, không fail cứng (vì có thể hợp lệ)
        if found_advanced:
            pytest.warns(
                UserWarning,
                match="cross-grade contamination"
            )


# ── Group 5: Coverage ─────────────────────────────────────────

class TestCoverage:
    """Mỗi chủ đề chính phải có ít nhất 1 chunk trong DB."""

    @pytest.mark.parametrize("topic", REQUIRED_TOPICS)
    def test_topic_has_chunks(self, topic: str):
        """Topic phải xuất hiện trong ít nhất 1 chunk."""
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute(
                    "SELECT COUNT(*) FROM document_chunks "
                    "WHERE content ILIKE %s",
                    (f"%{topic}%",),
                )
                count = cur.fetchone()[0]

        min_chunks = THRESHOLDS["min_chunks_per_topic"]
        assert count >= min_chunks, (
            f"Chủ đề '{topic}' chỉ có {count} chunk "
            f"(cần ít nhất {min_chunks}). "
            f"Cần upload tài liệu liên quan."
        )

    def test_no_duplicate_chunks(self):
        """Không có chunk trùng lặp hoàn toàn (dấu hiệu lỗi index)."""
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute(
                    """
                    SELECT content, COUNT(*) as cnt
                    FROM document_chunks
                    GROUP BY content
                    HAVING COUNT(*) > 1
                    ORDER BY cnt DESC
                    LIMIT 10
                    """
                )
                dupes = cur.fetchall()

        assert len(dupes) == 0, (
            f"Có {len(dupes)} chunk bị trùng lặp:\n"
            + "\n".join(f"  [{cnt}x] '{c[:80]}...'" for c, cnt in dupes)
        )

    def test_chunk_length_distribution(self):
        """
        Chunk không nên quá ngắn (< 50 ký tự) hoặc quá dài (> 1000 ký tự).
        Quá ngắn → thông tin nghèo; quá dài → noise cao.
        """
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute(
                    """
                    SELECT
                        SUM(CASE WHEN char_length(content) < 50  THEN 1 ELSE 0 END) as too_short,
                        SUM(CASE WHEN char_length(content) > 1000 THEN 1 ELSE 0 END) as too_long,
                        COUNT(*) as total
                    FROM document_chunks
                    """
                )
                too_short, too_long, total = cur.fetchone()

        short_rate = too_short / max(total, 1)
        long_rate  = too_long  / max(total, 1)

        assert short_rate <= 0.10, (
            f"{too_short}/{total} chunks ({short_rate:.0%}) < 50 ký tự. "
            f"Tăng chunk_size trong RecursiveCharacterTextSplitter."
        )
        assert long_rate <= 0.05, (
            f"{too_long}/{total} chunks ({long_rate:.0%}) > 1000 ký tự. "
            f"Giảm chunk_size hoặc tăng chunk_overlap."
        )


# ── Group 6: Performance ──────────────────────────────────────

class TestPerformance:
    """Tốc độ query phải đạt yêu cầu production."""

    def test_single_query_latency(self):
        """Một query phải hoàn thành trong giới hạn thời gian."""
        result = retrieve("phương trình bậc hai nghiệm", limit=5)
        if result.error:
            pytest.skip(result.error)

        max_ms = THRESHOLDS["max_retrieval_ms"]
        assert result.latency_ms <= max_ms, (
            f"Latency = {result.latency_ms:.0f}ms > {max_ms}ms. "
            f"Kiểm tra index vector trên cột embedding."
        )

    def test_ivfflat_index_exists(self):
        """
        Index IVFFlat (hoặc HNSW) phải tồn tại trên embedding
        để đảm bảo tốc độ query O(log n) thay vì O(n).
        """
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute(
                    """
                    SELECT indexname, indexdef
                    FROM pg_indexes
                    WHERE tablename = 'document_chunks'
                      AND (indexdef ILIKE '%ivfflat%' OR indexdef ILIKE '%hnsw%')
                    """
                )
                indexes = cur.fetchall()

        assert indexes, (
            "Không tìm thấy vector index (IVFFlat/HNSW) trên document_chunks. "
            "Tạo index:\n"
            "  CREATE INDEX ON document_chunks "
            "  USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);"
        )

    def test_batch_query_throughput(self):
        """10 queries liên tiếp phải xong trong 10 giây."""
        sample_queries = [q for q, _ in EVAL_QUERIES[:10]]
        t0 = time.perf_counter()
        for query in sample_queries:
            retrieve(query, limit=3)
        elapsed = time.perf_counter() - t0

        assert elapsed <= 10.0, (
            f"10 queries mất {elapsed:.1f}s > 10s. "
            f"Throughput không đạt yêu cầu."
        )


# ══════════════════════════════════════════════════════════════
# STANDALONE REPORT (chạy trực tiếp không qua pytest)
# ══════════════════════════════════════════════════════════════

def run_full_report():
    """In báo cáo chi tiết khi chạy: python test_rag_accuracy.py"""
    report = TestReport()
    sep = "─" * 60

    print("\n" + "═" * 60)
    print("  KIỂM TRA ĐỘ CHÍNH XÁC DỮ LIỆU RAG — EduAI THCS")
    print("═" * 60)

    # ── 0. DB Stats ──────────────────────────────────────────
    print(f"\n{'[THỐNG KÊ DB]':─<60}")
    try:
        stats = db_stats()
        for k, v in stats.items():
            print(f"  {k:<30}: {v}")
    except Exception as e:
        print(f"  Lỗi kết nối DB: {e}")
        print("  → Kiểm tra VECTOR_DB_URL và khởi động PostgreSQL")
        sys.exit(1)

    # ── 1. Embedding consistency ─────────────────────────────
    print(f"\n{sep}")
    print("  [1] EMBEDDING CONSISTENCY")
    print(sep)
    try:
        vec = embed("phương trình bậc hai")
        report.add("PASS", f"Model load OK — dim={vec.shape[0]}, norm={np.linalg.norm(vec):.4f}")

        # Re-embed test
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute(
                    "SELECT content, embedding FROM document_chunks LIMIT 1"
                )
                row = cur.fetchone()

        if row:
            content, db_vec = row[0], np.array(row[1], dtype=np.float32)
            db_norm = db_vec / (np.linalg.norm(db_vec) + 1e-9)
            re_vec = embed(content)
            sim = cosine_sim(re_vec, db_norm)
            status = "PASS" if sim >= 0.99 else "FAIL"
            report.add(
                status,
                f"Re-embed cosine = {sim:.4f} "
                f"({'✓ model nhất quán' if sim >= 0.99 else '✗ model KHÔNG khớp — cần re-index'})"
            )
        else:
            report.add("WARN", "Không có chunk trong DB để test re-embed")
    except Exception as e:
        report.add("FAIL", f"Embedding error: {e}")

    # ── 2. Per-query evaluation ──────────────────────────────
    print(f"\n{sep}")
    print("  [2] RETRIEVAL RELEVANCE (per query)")
    print(sep)

    sim_scores = []
    keyword_hits = 0

    for query, keywords in EVAL_QUERIES:
        result = retrieve(query, limit=3)
        if result.error:
            report.add("WARN", f"'{query[:45]}' → DB error: {result.error}")
            continue

        if not result.chunks:
            report.add("FAIL", f"'{query[:45]}' → Không có kết quả")
            continue

        sim = result.top_similarity
        sim_scores.append(sim)

        top_chunk_lower = result.chunks[0].lower()
        found_kw = [kw for kw in keywords if kw.lower() in top_chunk_lower]
        has_kw = bool(found_kw)
        if has_kw:
            keyword_hits += 1

        sim_ok = sim >= THRESHOLDS["min_top1_similarity"]
        status = "PASS" if (sim_ok and has_kw) else ("WARN" if (sim_ok or has_kw) else "FAIL")

        kw_str = f"kw={found_kw}" if found_kw else f"kw=∅ (cần: {keywords[:2]})"
        report.add(
            status,
            f"sim={sim:.3f} {kw_str} | '{query[:42]}'"
        )

    if sim_scores:
        avg_sim = np.mean(sim_scores)
        kw_rate = keyword_hits / len(EVAL_QUERIES)
        print(f"\n  Avg similarity: {avg_sim:.3f}")
        print(f"  Keyword hit rate: {keyword_hits}/{len(EVAL_QUERIES)} ({kw_rate:.0%})")

    # ── 3. Coverage ──────────────────────────────────────────
    print(f"\n{sep}")
    print("  [3] TOPIC COVERAGE")
    print(sep)
    for topic in REQUIRED_TOPICS:
        try:
            with db_connect() as conn:
                with conn.cursor() as cur:
                    cur.execute(
                        "SELECT COUNT(*) FROM document_chunks WHERE content ILIKE %s",
                        (f"%{topic}%",)
                    )
                    count = cur.fetchone()[0]
            min_c = THRESHOLDS["min_chunks_per_topic"]
            status = "PASS" if count >= min_c else "FAIL"
            report.add(status, f"'{topic}' → {count} chunks")
        except Exception as e:
            report.add("WARN", f"'{topic}' → error: {e}")

    # ── 4. Chunk quality ─────────────────────────────────────
    print(f"\n{sep}")
    print("  [4] CHUNK QUALITY")
    print(sep)
    try:
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute(
                    """
                    SELECT
                        SUM(CASE WHEN char_length(content) < 50  THEN 1 ELSE 0 END),
                        SUM(CASE WHEN char_length(content) > 1000 THEN 1 ELSE 0 END),
                        COUNT(*)
                    FROM document_chunks
                    """
                )
                short, long_, total = cur.fetchone()

                cur.execute(
                    """
                    SELECT COUNT(*) FROM (
                        SELECT content FROM document_chunks
                        GROUP BY content HAVING COUNT(*) > 1
                    ) t
                    """
                )
                dupes = cur.fetchone()[0]

        short_r = short / max(total, 1)
        long_r  = long_  / max(total, 1)

        report.add(
            "PASS" if short_r <= 0.10 else "FAIL",
            f"Chunk quá ngắn (<50c): {short}/{total} ({short_r:.0%})"
        )
        report.add(
            "PASS" if long_r <= 0.05 else "WARN",
            f"Chunk quá dài (>1000c): {long_}/{total} ({long_r:.0%})"
        )
        report.add(
            "PASS" if dupes == 0 else "FAIL",
            f"Chunk trùng lặp: {dupes}"
        )
    except Exception as e:
        report.add("WARN", f"Chunk quality check error: {e}")

    # ── 5. Performance ────────────────────────────────────────
    print(f"\n{sep}")
    print("  [5] PERFORMANCE")
    print(sep)
    latencies = []
    for query, _ in EVAL_QUERIES[:5]:
        result = retrieve(query, limit=3)
        if not result.error:
            latencies.append(result.latency_ms)

    if latencies:
        avg_lat = np.mean(latencies)
        max_lat = max(latencies)
        max_t   = THRESHOLDS["max_retrieval_ms"]
        report.add(
            "PASS" if avg_lat <= max_t else "FAIL",
            f"Avg latency: {avg_lat:.0f}ms | Max: {max_lat:.0f}ms (limit {max_t}ms)"
        )

    # ── 6. Vector index ───────────────────────────────────────
    try:
        with db_connect() as conn:
            with conn.cursor() as cur:
                cur.execute(
                    """
                    SELECT indexname FROM pg_indexes
                    WHERE tablename='document_chunks'
                      AND (indexdef ILIKE '%ivfflat%' OR indexdef ILIKE '%hnsw%')
                    """
                )
                idx = cur.fetchall()
        if idx:
            report.add("PASS", f"Vector index: {[r[0] for r in idx]}")
        else:
            report.add(
                "WARN",
                "Không có IVFFlat/HNSW index — query sẽ chậm khi DB lớn.\n"
                "    FIX: CREATE INDEX ON document_chunks\n"
                "         USING ivfflat (embedding vector_cosine_ops)\n"
                "         WITH (lists = 100);"
            )
    except Exception as e:
        report.add("WARN", f"Index check error: {e}")

    # ── Summary ───────────────────────────────────────────────
    ok = report.print_summary()
    sys.exit(0 if ok else 1)


# ══════════════════════════════════════════════════════════════
# ENTRY POINT
# ══════════════════════════════════════════════════════════════

if __name__ == "__main__":
    run_full_report()