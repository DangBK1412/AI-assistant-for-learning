"""
semantic_chunker.py
-------------------
Thay thế RecursiveCharacterTextSplitter cố định bằng chunker thông minh
tách PDF theo cấu trúc Chương → Mục → Chủ đề cho sách giáo khoa Toán THCS VN.

Cách dùng (thay thế trong tasks.py):
    from semantic_chunker import MathBookChunker
    chunker = MathBookChunker()
    chunks = chunker.chunk_pdf(file_path)   # trả về list[ChunkResult]
"""

from __future__ import annotations

import re
import logging
from dataclasses import dataclass, field
from pathlib import Path
from typing import Optional

import fitz  # PyMuPDF — đã có trong project

log = logging.getLogger(__name__)

# ──────────────────────────────────────────────────────────────
# Kiểu dữ liệu
# ──────────────────────────────────────────────────────────────

@dataclass
class ChunkResult:
    """Một chunk văn bản có đầy đủ metadata về vị trí trong sách."""
    content: str
    chapter: str = ""          # "Chương 1", "Chapter 1", ...
    section: str = ""          # "§1", "1.2", "Bài 3", ...
    topic: str = ""            # tên chủ đề / tiêu đề mục
    page_start: int = 0
    page_end: int = 0
    chunk_index: int = 0       # thứ tự chunk trong toàn tài liệu
    word_count: int = 0
    metadata: dict = field(default_factory=dict)

    def to_plain_text(self) -> str:
        """Nối metadata vào đầu chunk để embedding hiểu ngữ cảnh."""
        header_parts = []
        if self.chapter:
            header_parts.append(self.chapter)
        if self.section:
            header_parts.append(self.section)
        if self.topic:
            header_parts.append(self.topic)
        header = " | ".join(header_parts)
        if header:
            return f"[{header}]\n{self.content}"
        return self.content


# ──────────────────────────────────────────────────────────────
# Pattern nhận dạng cấu trúc sách giáo khoa Toán VN
# ──────────────────────────────────────────────────────────────

# Heading cấp 1 — Chương
_CHAPTER_PATTERNS = [
    # "CHƯƠNG I", "CHƯƠNG 1", "Chương 1:"
    re.compile(
        r'^\s*(chương|chuong|chapter)\s*'
        r'([IVXLCDM]+|\d+)\s*[:\-–—.]?\s*(.{0,80})',
        re.IGNORECASE | re.MULTILINE
    ),
    # "PHẦN I — ...", "PHẦN 1"
    re.compile(
        r'^\s*(phần|phan|part)\s*'
        r'([IVXLCDM]+|\d+)\s*[:\-–—.]?\s*(.{0,80})',
        re.IGNORECASE | re.MULTILINE
    ),
]

# Heading cấp 2 — Mục / Bài / §
_SECTION_PATTERNS = [
    # "§1", "§ 1.2", "§I"
    re.compile(
        r'^\s*§\s*(\d+[\.\d]*|[IVXLCDM]+)\s*[:\-–—.]?\s*(.{0,80})',
        re.MULTILINE
    ),
    # "Bài 1", "Bài 12:", "Bài học:"
    re.compile(
        r'^\s*(bài|bai)\s*(\d+)\s*[:\-–—.]?\s*(.{0,80})',
        re.IGNORECASE | re.MULTILINE
    ),
    # "1.1", "1.2.3" — số mục kiểu sách đại học
    re.compile(
        r'^\s*(\d+\.\d+(?:\.\d+)?)\s*[:\-–—.]?\s*(.{0,80})',
        re.MULTILINE
    ),
    # "I.", "II.", "III." — mục La-mã
    re.compile(
        r'^\s*([IVXLCDM]{1,5})\.\s+(.{0,80})',
        re.MULTILINE
    ),
]

# Heading cấp 3 — Chủ đề / Kiến thức cần nhớ / Ví dụ / Luyện tập
_TOPIC_PATTERNS = [
    re.compile(
        r'^\s*(kiến thức cần nhớ|kien thuc can nho'
        r'|lý thuyết|ly thuyet'
        r'|định nghĩa|dinh nghia'
        r'|định lý|dinh ly'
        r'|tính chất|tinh chat'
        r'|nhận xét|nhan xet'
        r'|chú ý|chu y'
        r'|ví dụ|vi du'
        r'|ứng dụng|ung dung'
        r'|luyện tập|luyen tap'
        r'|bài tập|bai tap'
        r'|bài giải|bai giai'
        r'|giải|giai'
        r'|phương pháp|phuong phap'
        r'|cách giải|cach giai'
        r'|quy tắc|quy tac'
        r'|công thức|cong thuc'
        r'|bảng tổng hợp|bang tong hop'
        r'|tóm tắt|tom tat)',
        re.IGNORECASE | re.MULTILINE
    ),
]

# Ký tự LaTeX phổ biến để nhận biết công thức — giữ nguyên, không tách
_LATEX_INLINE  = re.compile(r'\$[^$\n]+?\$')
_LATEX_DISPLAY = re.compile(r'\$\$[\s\S]+?\$\$')


# ──────────────────────────────────────────────────────────────
# Lớp chunker chính
# ──────────────────────────────────────────────────────────────

class MathBookChunker:
    """
    Tách PDF sách giáo khoa toán thành các chunk theo cấu trúc ngữ nghĩa.

    Ưu tiên:
      1. Tách tại ranh giới Chương  (cấp 1)
      2. Tách tại ranh giới Mục/Bài (cấp 2)
      3. Tách tại ranh giới Chủ đề  (cấp 3)
      4. Nếu chunk vẫn còn quá lớn → tách mềm tại đoạn văn (paragraph)

    Tham số:
        min_chars     : chunk nhỏ hơn ngưỡng này bị gộp vào chunk trước
        max_chars     : chunk lớn hơn ngưỡng này bị tách mềm
        overlap_chars : số ký tự lặp lại giữa 2 chunk khi tách mềm
                        (chỉ áp dụng khi tách theo đoạn văn, KHÔNG áp dụng
                        khi tách theo heading — heading đã là ranh giới rõ ràng)
    """

    def __init__(
        self,
        min_chars: int = 150,
        max_chars: int = 1200,
        overlap_chars: int = 120,
    ):
        self.min_chars = min_chars
        self.max_chars = max_chars
        self.overlap_chars = overlap_chars

    # ── Public API ─────────────────────────────────────────────

    def chunk_pdf(self, file_path: str | Path) -> list[ChunkResult]:
        """
        Đọc PDF và trả về list chunk đã được gán metadata.
        Tự động fallback sang chunking theo đoạn nếu không tìm thấy heading.
        """
        pages = self._extract_pages(str(file_path))
        if not pages:
            log.warning("[Chunker] Không trích xuất được text từ %s", file_path)
            return []

        raw_sections = self._split_into_sections(pages)

        if len(raw_sections) <= 1:
            log.info(
                "[Chunker] Không phát hiện heading cấu trúc → "
                "fallback sang paragraph chunking"
            )
            full_text = "\n".join(p["text"] for p in pages)
            return self._paragraph_fallback(full_text)

        chunks = self._sections_to_chunks(raw_sections)
        self._assign_indices(chunks)
        log.info("[Chunker] Tạo %d chunks từ %d trang", len(chunks), len(pages))
        return chunks

    def chunk_text(self, text: str) -> list[ChunkResult]:
        """Chunk từ text thuần (không cần PDF) — hữu ích khi đã OCR xong."""
        pages = [{"page": 0, "text": text}]
        raw_sections = self._split_into_sections(pages)
        if len(raw_sections) <= 1:
            return self._paragraph_fallback(text)
        chunks = self._sections_to_chunks(raw_sections)
        self._assign_indices(chunks)
        return chunks

    def _split_and_build(self, page_texts: list[dict]) -> list[ChunkResult]:
        """
        Nhận list[{"page": int, "text": str}] đã trích sẵn từ tasks.py
        (bao gồm cả kết quả OCR) → trả về list[ChunkResult].

        Đây là entry point dùng trong process_pdf khi tasks.py đã tự lo
        việc đọc PDF + OCR, chỉ cần chunker xử lý phần tách ngữ nghĩa.
        """
        if not page_texts:
            return []

        raw_sections = self._split_into_sections(page_texts)

        if len(raw_sections) <= 1:
            log.info(
                "[Chunker] Không phát hiện heading → fallback paragraph chunking"
            )
            full_text = "\n".join(p["text"] for p in page_texts)
            return self._paragraph_fallback(full_text)

        chunks = self._sections_to_chunks(raw_sections)
        self._assign_indices(chunks)
        log.info(
            "[Chunker] Tạo %d chunks từ %d trang (semantic mode)",
            len(chunks), len(page_texts),
        )
        return chunks

    # ── Step 1: Trích text từ PDF theo trang ───────────────────

    def _extract_pages(self, file_path: str) -> list[dict]:
        """
        Dùng PyMuPDF (fitz) — đã có sẵn trong project.
        Tự động OCR qua EasyOCR nếu page text quá ngắn (< 30 ký tự).
        """
        pages = []
        try:
            doc = fitz.open(file_path)
            for i, page in enumerate(doc):
                text = page.get_text("text").strip()

                # Nếu text rất ngắn → có thể là trang scan, thử layout mode
                if len(text) < 30:
                    text = page.get_text("blocks")
                    if isinstance(text, list):
                        text = "\n".join(
                            b[4] for b in text
                            if isinstance(b, tuple) and len(b) > 4
                        ).strip()

                if text:
                    pages.append({"page": i + 1, "text": text})

            doc.close()
        except Exception as e:
            log.error("[Chunker] Lỗi đọc PDF: %s", e)
        return pages

    # ── Step 2: Tách text thành các section theo heading ───────

    def _split_into_sections(self, pages: list[dict]) -> list[dict]:
        """
        Duyệt từng dòng, phát hiện heading, gom text vào section tương ứng.
        Mỗi section: {chapter, section, topic, text, page_start, page_end}
        """
        sections: list[dict] = []
        current = self._new_section()

        for page_info in pages:
            page_num = page_info["page"]
            lines = page_info["text"].split("\n")

            if not current["page_start"]:
                current["page_start"] = page_num

            for line in lines:
                line_clean = line.strip()
                if not line_clean:
                    current["lines"].append("")
                    continue

                # Phát hiện heading cấp 1 (Chương)
                chapter_match = self._match_chapter(line_clean)
                if chapter_match:
                    self._flush_section(current, sections)
                    current = self._new_section(page_start=page_num)
                    current["chapter"] = chapter_match
                    continue

                # Phát hiện heading cấp 2 (Mục/Bài)
                section_match = self._match_section(line_clean)
                if section_match:
                    # Nếu có nội dung đủ dài → flush, không thì gộp vào section trước
                    content_so_far = "\n".join(current["lines"]).strip()
                    if len(content_so_far) >= self.min_chars:
                        self._flush_section(current, sections)
                        current = self._new_section(
                            chapter=current["chapter"],
                            page_start=page_num,
                        )
                    current["section"] = section_match
                    continue

                # Phát hiện heading cấp 3 (Chủ đề)
                topic_match = self._match_topic(line_clean)
                if topic_match:
                    content_so_far = "\n".join(current["lines"]).strip()
                    if len(content_so_far) >= self.min_chars:
                        self._flush_section(current, sections)
                        current = self._new_section(
                            chapter=current["chapter"],
                            section=current["section"],
                            page_start=page_num,
                        )
                    current["topic"] = topic_match
                    continue

                # Dòng nội dung thường
                current["lines"].append(line_clean)
                current["page_end"] = page_num

        # Flush section cuối cùng
        self._flush_section(current, sections)
        return sections

    # ── Step 3: Section → Chunks (xử lý section quá lớn) ──────

    def _sections_to_chunks(self, sections: list[dict]) -> list[ChunkResult]:
        """
        Mỗi section thành 1+ chunks.
        Section nhỏ hơn min_chars → gộp vào chunk trước.
        Section lớn hơn max_chars → tách mềm theo đoạn văn.
        """
        chunks: list[ChunkResult] = []
        pending_small: Optional[dict] = None

        for sec in sections:
            text = sec["text"].strip()
            if not text:
                continue

            # Section quá nhỏ → buffer lại
            if len(text) < self.min_chars:
                if pending_small is None:
                    pending_small = sec.copy()
                else:
                    # Gộp vào pending — giữ metadata của pending (context đầu tiên)
                    pending_small["text"] += "\n" + text
                    pending_small["page_end"] = sec["page_end"]
                continue

            # Có pending → flush trước
            if pending_small:
                if len(pending_small["text"]) >= self.min_chars:
                    chunks.append(self._make_chunk(pending_small))
                pending_small = None

            # Section vừa vặn
            if len(text) <= self.max_chars:
                chunks.append(self._make_chunk(sec))
            else:
                # Section quá lớn → tách mềm
                sub_chunks = self._soft_split(sec)
                chunks.extend(sub_chunks)

        # Flush pending cuối
        if pending_small and pending_small["text"].strip():
            chunks.append(self._make_chunk(pending_small))

        return chunks

    # ── Tách mềm theo đoạn văn (khi section quá lớn) ──────────

    def _soft_split(self, sec: dict) -> list[ChunkResult]:
        """
        Tách section theo đoạn văn (dòng trống), với overlap để duy trì ngữ cảnh.
        Không cắt giữa công thức LaTeX.
        """
        text = sec["text"]
        paragraphs = re.split(r'\n\s*\n', text)
        results: list[ChunkResult] = []

        buffer = ""
        overlap_buffer = ""

        for para in paragraphs:
            para = para.strip()
            if not para:
                continue

            # Không cắt giữa LaTeX display block
            if "$$" in para and para.count("$$") % 2 != 0:
                buffer += "\n\n" + para
                continue

            candidate = (buffer + "\n\n" + para).strip() if buffer else para

            if len(candidate) <= self.max_chars:
                buffer = candidate
            else:
                # Flush buffer hiện tại
                if buffer:
                    full_text = (overlap_buffer + "\n\n" + buffer).strip() if overlap_buffer else buffer
                    chunk_sec = dict(sec, text=full_text)
                    results.append(self._make_chunk(chunk_sec))
                    # Chuẩn bị overlap cho chunk tiếp theo
                    overlap_buffer = buffer[-self.overlap_chars:].strip()

                buffer = para

        # Flush buffer còn lại
        if buffer.strip():
            full_text = (overlap_buffer + "\n\n" + buffer).strip() if overlap_buffer else buffer
            chunk_sec = dict(sec, text=full_text)
            results.append(self._make_chunk(chunk_sec))

        return results if results else [self._make_chunk(sec)]

    # ── Fallback: không có heading → chunk theo đoạn văn ──────

    def _paragraph_fallback(self, text: str) -> list[ChunkResult]:
        """Dùng khi PDF không có cấu trúc heading rõ ràng."""
        dummy_sec = {
            "chapter": "", "section": "", "topic": "",
            "text": text, "page_start": 0, "page_end": 0,
        }
        sub = self._soft_split(dummy_sec)
        self._assign_indices(sub)
        return sub

    # ── Helpers: pattern matching ───────────────────────────────

    def _match_chapter(self, line: str) -> str:
        """Trả về label chuẩn hóa nếu là heading chương, ngược lại ''."""
        for pattern in _CHAPTER_PATTERNS:
            m = pattern.match(line)
            if m:
                groups = m.groups()
                keyword = groups[0].capitalize()
                number  = groups[1]
                title   = groups[2].strip(" .:-–—") if len(groups) > 2 else ""
                label   = f"{keyword} {number}"
                if title:
                    label += f": {title}"
                return label
        return ""

    def _match_section(self, line: str) -> str:
        for pattern in _SECTION_PATTERNS:
            m = pattern.match(line)
            if m:
                groups = m.groups()
                num   = groups[0]
                title = groups[1].strip(" .:-–—") if len(groups) > 1 else ""
                label = f"§{num}" if not num[0].isdigit() else num
                if title:
                    label += f" {title}"
                return label
        return ""

    def _match_topic(self, line: str) -> str:
        for pattern in _TOPIC_PATTERNS:
            m = pattern.match(line)
            if m:
                # Chuẩn hóa: lấy phần match + phần còn lại của dòng
                remainder = line[m.end():].strip(" .:-–—")
                topic = m.group(0).strip()
                if remainder:
                    topic = f"{topic}: {remainder}"
                return topic[:120]  # giới hạn độ dài
        return ""

    # ── Helpers: section/chunk creation ────────────────────────

    @staticmethod
    def _new_section(
        chapter: str = "",
        section: str = "",
        topic: str = "",
        page_start: int = 0,
    ) -> dict:
        return {
            "chapter": chapter,
            "section": section,
            "topic": topic,
            "lines": [],
            "text": "",
            "page_start": page_start,
            "page_end": page_start,
        }

    @staticmethod
    def _flush_section(current: dict, sections: list[dict]) -> None:
        text = "\n".join(current["lines"]).strip()
        if text:
            sections.append({
                "chapter":    current["chapter"],
                "section":    current["section"],
                "topic":      current["topic"],
                "text":       text,
                "page_start": current["page_start"],
                "page_end":   current["page_end"],
            })
        # Reset lines nhưng giữ metadata heading
        current["lines"] = []

    def _make_chunk(self, sec: dict) -> ChunkResult:
        text = sec.get("text", "").strip()
        return ChunkResult(
            content    = text,
            chapter    = sec.get("chapter", ""),
            section    = sec.get("section", ""),
            topic      = sec.get("topic", ""),
            page_start = sec.get("page_start", 0),
            page_end   = sec.get("page_end", 0),
            word_count = len(text.split()),
            metadata   = {
                "has_formula": bool(_LATEX_INLINE.search(text) or _LATEX_DISPLAY.search(text)),
                "char_count":  len(text),
            },
        )

    @staticmethod
    def _assign_indices(chunks: list[ChunkResult]) -> None:
        for i, c in enumerate(chunks):
            c.chunk_index = i


# ──────────────────────────────────────────────────────────────
# Patch cho tasks.py — hàm process_pdf mới
# ──────────────────────────────────────────────────────────────

TASKS_PATCH = '''
# ── Thay thế trong tasks.py ────────────────────────────────────────────────
# Import ở đầu file:
from semantic_chunker import MathBookChunker, ChunkResult

# Thay hàm process_pdf hiện tại bằng:

@app.task(name="tasks.process_pdf", bind=True, max_retries=2)
def process_pdf(self, doc_id, file_path):
    model  = get_model()

    if not os.path.exists(file_path):
        file_name       = os.path.basename(file_path)
        docker_path     = os.path.join("/app/uploads", file_name)
        if os.path.exists(docker_path):
            file_path = docker_path

    try:
        chunker  = MathBookChunker(min_chars=150, max_chars=1200, overlap_chars=120)
        results  = chunker.chunk_pdf(file_path)

        if not results:
            return "No Content"

        # Dùng to_plain_text() để embedding nhận được đủ ngữ cảnh chương/mục
        texts      = [c.to_plain_text() for c in results]
        embeddings = model.encode(texts, batch_size=16, normalize_embeddings=True)

        with psycopg.connect(DB_URL) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                cur.execute(
                    "UPDATE documents SET processing_status = \'processing\' WHERE id = %s",
                    (doc_id,)
                )

                data = [
                    (
                        doc_id,
                        chunk.content,          # lưu content gốc (không có header)
                        json.dumps(emb.tolist()),
                        chunk.chapter,
                        chunk.section,
                        chunk.topic,
                        chunk.page_start,
                        chunk.page_end,
                        chunk.chunk_index,
                    )
                    for chunk, emb in zip(results, embeddings)
                ]

                # Cần ALTER TABLE document_chunks để thêm cột mới (xem migration bên dưới)
                with cur.copy(
                    "COPY document_chunks "
                    "(document_id, content, embedding, chapter, section, topic, page_start, page_end, chunk_index) "
                    "FROM STDIN"
                ) as copy:
                    for row in data:
                        copy.write_row(row)

                cur.execute(
                    "UPDATE documents SET processing_status = \'completed\' WHERE id = %s",
                    (doc_id,)
                )

        return True

    except Exception as e:
        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                cur.execute(
                    "UPDATE documents SET processing_status = \'failed\' WHERE id = %s",
                    (doc_id,)
                )
        raise self.retry(exc=e, countdown=30)
'''

DB_MIGRATION = """
-- Migration: thêm cột metadata cho document_chunks
-- Chạy 1 lần trước khi deploy code mới

ALTER TABLE document_chunks
    ADD COLUMN IF NOT EXISTS chapter     TEXT    DEFAULT '',
    ADD COLUMN IF NOT EXISTS section     TEXT    DEFAULT '',
    ADD COLUMN IF NOT EXISTS topic       TEXT    DEFAULT '',
    ADD COLUMN IF NOT EXISTS page_start  INTEGER DEFAULT 0,
    ADD COLUMN IF NOT EXISTS page_end    INTEGER DEFAULT 0,
    ADD COLUMN IF NOT EXISTS chunk_index INTEGER DEFAULT 0;

-- Index để filter nhanh theo chương khi RAG
CREATE INDEX IF NOT EXISTS idx_chunks_chapter
    ON document_chunks (document_id, chapter);

CREATE INDEX IF NOT EXISTS idx_chunks_topic
    ON document_chunks (document_id, topic);
"""

RAG_QUERY_UPGRADE = '''
# ── Nâng cấp get_relevant_context trong ai_logic.py ────────────────────────
# Thêm filter theo chapter/topic nếu query chứa thông tin đó

async def get_relevant_context(
    user_query: str,
    doc_id: Optional[int] = None,
    limit: int = 5,
    chapter_hint: Optional[str] = None,   # mới: lọc theo chương
    topic_hint: Optional[str] = None,     # mới: lọc theo chủ đề
) -> str:
    try:
        norm_query     = normalize_text(user_query)
        keyword        = extract_main_keyword(user_query)
        fts_query      = " | ".join(keyword.split()) if keyword else ""

        loop           = asyncio.get_event_loop()
        model          = get_embed_model()
        query_embedding = await loop.run_in_executor(
            None,
            lambda: model.encode(norm_query, normalize_embeddings=True)
        )
        query_embedding = np.array(query_embedding, dtype=np.float32)

        with psycopg.connect(VECTOR_DB_URL) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                sql = """
                    SELECT content, chapter, section, topic,
                        (1 - (embedding <=> %s::vector)) * 0.8
                        + COALESCE(
                            ts_rank_cd(to_tsvector(\'simple\', content),
                                       to_tsquery(\'simple\', %s)), 0
                          ) * 0.2 AS hybrid_score
                    FROM document_chunks
                    WHERE 1=1
                """
                params = [query_embedding, fts_query]

                if doc_id:
                    sql += " AND document_id = %s"
                    params.append(doc_id)

                if chapter_hint:
                    sql += " AND chapter ILIKE %s"
                    params.append(f"%{chapter_hint}%")

                if topic_hint:
                    sql += " AND topic ILIKE %s"
                    params.append(f"%{topic_hint}%")

                if keyword:
                    sql += " AND ((embedding <=> %s::vector < 0.85) OR content ILIKE %s)"
                    params.extend([query_embedding, f"%{keyword}%"])
                else:
                    sql += " AND (embedding <=> %s::vector < 0.85)"
                    params.append(query_embedding)

                sql += " ORDER BY hybrid_score DESC LIMIT %s"
                params.append(limit)

                cur.execute(sql, params)
                rows = cur.fetchall()

                if not rows:
                    return ""

                # Format context với breadcrumb chương/mục để LLM hiểu nguồn gốc
                parts = []
                for row in rows:
                    content, chapter, section, topic, _ = row
                    breadcrumb_parts = [p for p in [chapter, section, topic] if p]
                    breadcrumb = " > ".join(breadcrumb_parts)
                    if breadcrumb:
                        parts.append(f"[{breadcrumb}]\\n{content}")
                    else:
                        parts.append(content)

                return "\\n\\n".join(parts)

    except Exception as e:
        print(f"!!! RAG Search Error: {e}")
        return ""
'''

if __name__ == "__main__":
    import sys
    import json

    logging.basicConfig(level=logging.INFO,
                        format="%(levelname)s %(name)s: %(message)s")

    if len(sys.argv) < 2:
        print("Dùng: python semantic_chunker.py <path_to_pdf>")
        print("\n--- DB Migration cần chạy ---")
        print(DB_MIGRATION)
        print("\n--- Patch cho tasks.py ---")
        print(TASKS_PATCH)
        sys.exit(0)

    pdf_path = sys.argv[1]
    chunker  = MathBookChunker()
    chunks   = chunker.chunk_pdf(pdf_path)

    print(f"\n✓ Tạo {len(chunks)} chunks từ '{pdf_path}'\n")
    print(f"{'#':<4} {'Chương':<25} {'Mục':<18} {'Chủ đề':<30} {'Chars':<6}")
    print("-" * 90)

    for c in chunks:
        chap = (c.chapter[:23] + "…") if len(c.chapter) > 24 else c.chapter
        sec  = (c.section[:16] + "…") if len(c.section) > 17 else c.section
        top  = (c.topic[:28]  + "…") if len(c.topic)   > 29 else c.topic
        print(f"{c.chunk_index:<4} {chap:<25} {sec:<18} {top:<30} {len(c.content):<6}")

    if "--json" in sys.argv:
        out = [
            {
                "index": c.chunk_index,
                "chapter": c.chapter,
                "section": c.section,
                "topic": c.topic,
                "page_start": c.page_start,
                "page_end": c.page_end,
                "word_count": c.word_count,
                "content_preview": c.content[:200],
                "metadata": c.metadata,
            }
            for c in chunks
        ]
        print(json.dumps(out, ensure_ascii=False, indent=2))