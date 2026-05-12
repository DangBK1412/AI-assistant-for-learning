"""
Run:
    python benchmark_models.py                    # benchmark model + RAG
    python benchmark_models.py --models qwen2.5:3b,gemma2:2b
    python benchmark_models.py --skip-rag         # chỉ benchmark model
    python benchmark_models.py --rag-only         # chỉ benchmark RAG
    python benchmark_models.py --output results.json
"""

import argparse
import asyncio
import json
import time
import re
import os
import sys
from dataclasses import dataclass, field, asdict
from typing import Optional
import ollama

# ── Test cases — đại diện cho các loại câu hỏi trong EduAI ──────────────────

TEST_CASES = [
    # --- Tính toán cơ bản ---
    {
        "id": "calc_01",
        "category": "Số học",
        "prompt": "Tính: 2^8 bằng bao nhiêu? Chỉ trả lời số.",
        "expected": "256",
        "check_type": "exact_number",
    },
    {
        "id": "calc_02",
        "category": "Số học",
        "prompt": "ƯCLN của 48 và 36 là bao nhiêu? Chỉ trả lời số.",
        "expected": "12",
        "check_type": "exact_number",
    },
    {
        "id": "calc_03",
        "category": "Đại số",
        "prompt": "Giải phương trình: 2x + 6 = 0. Nghiệm x = ?",
        "expected": "-3",
        "check_type": "exact_number",
    },
    {
        "id": "calc_04",
        "category": "Hình học",
        "prompt": "Tam giác vuông có hai cạnh góc vuông là 3 và 4. Cạnh huyền bằng bao nhiêu?",
        "expected": "5",
        "check_type": "exact_number",
    },
    {
        "id": "calc_05",
        "category": "Số học",
        "prompt": "Tổng các số nguyên từ 1 đến 20 là bao nhiêu?",
        "expected": "210",
        "check_type": "exact_number",
    },
    # --- Giải thích khái niệm (đánh giá thủ công) ---
    {
        "id": "explain_01",
        "category": "Khái niệm",
        "prompt": (
            "Giải thích định lý Pythagore cho học sinh lớp 8 "
            "bằng tiếng Việt, ngắn gọn trong 3 câu."
        ),
        "expected": "pythagore",          # kiểm tra keyword
        "check_type": "keyword",
    },
    {
        "id": "explain_02",
        "category": "Khái niệm",
        "prompt": "Số nguyên tố là gì? Cho 3 ví dụ.",
        "expected": "nguyên tố",
        "check_type": "keyword",
    },
    # --- Ngôn ngữ (phát hiện lỗi tiếng Anh / hallucination) ---
    {
        "id": "lang_01",
        "category": "Ngôn ngữ",
        "prompt": (
            "Giải bài toán sau bằng tiếng Việt: "
            "Tìm x biết 3x - 9 = 0"
        ),
        "expected": "3",
        "check_type": "lang_and_number",  # vừa check số vừa check tiếng Việt
    },
    # --- Tốc độ (latency) ---
    {
        "id": "speed_01",
        "category": "Tốc độ",
        "prompt": "Tính 15 × 24.",
        "expected": "360",
        "check_type": "exact_number",
    },
]

# ── RAG test cases — đo chất lượng context trả về từ vector DB ───────────────
# Mỗi case định nghĩa query + keyword BẮT BUỘC phải xuất hiện trong context
# nếu RAG hoạt động đúng. Keyword lấy từ nội dung sách giáo khoa đã index.

RAG_TEST_CASES = [
    {
        "id": "rag_01",
        "category": "RAG - Số học",
        "query": "lũy thừa với số mũ tự nhiên",
        "must_keywords": ["lũy thừa", "cơ số", "số mũ"],    # ít nhất 1 phải có
        "must_not":      ["error", "exception"],              # không được xuất hiện
    },
    {
        "id": "rag_02",
        "category": "RAG - Số học",
        "query": "ước chung lớn nhất UCLN hai số",
        "must_keywords": ["ước", "ưcln", "phân tích"],
        "must_not":      [],
    },
    {
        "id": "rag_03",
        "category": "RAG - Đại số",
        "query": "phương trình bậc nhất một ẩn cách giải",
        "must_keywords": ["phương trình", "ẩn", "nghiệm"],
        "must_not":      [],
    },
    {
        "id": "rag_04",
        "category": "RAG - Hình học",
        "query": "định lý pythagore tam giác vuông",
        "must_keywords": ["pythagore", "cạnh huyền", "vuông"],
        "must_not":      [],
    },
    {
        "id": "rag_05",
        "category": "RAG - Đại số",
        "query": "hằng đẳng thức đáng nhớ bình phương tổng",
        "must_keywords": ["hằng đẳng thức", "bình phương"],
        "must_not":      [],
    },
    {
        "id": "rag_06",
        "category": "RAG - Relevance",
        "query": "thời tiết hôm nay ở Hà Nội",          # query ngoài phạm vi toán
        "must_keywords": [],                              # không cần keyword cụ thể
        "must_not":      [],
        "expect_empty":  True,                            # RAG nên trả về rỗng/ít liên quan
    },
]

# ── RAG benchmark ─────────────────────────────────────────────────────────────

@dataclass
class RAGResult:
    test_id:          str
    category:         str
    query:            str
    context:          str          # context thô trả về từ get_relevant_context
    context_len:      int          # độ dài context (chars)
    chunk_count:      int          # số đoạn trong context
    latency_ms:       int
    keywords_found:   list[str]    # keyword yêu cầu có mặt
    keywords_missing: list[str]    # keyword yêu cầu nhưng thiếu
    forbidden_found:  list[str]    # từ bị cấm xuất hiện
    expect_empty:     bool
    score:            float        # 0.0 - 1.0
    passed:           bool
    note:             str


def _score_rag(
    context: str,
    must_keywords: list[str],
    must_not: list[str],
    expect_empty: bool,
) -> RAGResult:
    """Tính điểm cho một RAG result (không cần async)."""
    ctx_lower = context.lower()
    chunks    = [c.strip() for c in context.split("\n\n") if c.strip()]

    found   = [kw for kw in must_keywords if kw.lower() in ctx_lower]
    missing = [kw for kw in must_keywords if kw.lower() not in ctx_lower]
    forb    = [kw for kw in must_not      if kw.lower() in ctx_lower]

    if expect_empty:
        # Case ngoài phạm vi: RAG trả về ít context = tốt
        passed = len(context.strip()) < 300
        score  = 1.0 if passed else max(0.0, 1.0 - len(context) / 3000)
        note   = "expect_empty: " + ("OK (ngắn)" if passed else f"FAIL ({len(context)} chars)")
    elif not must_keywords:
        passed = len(forb) == 0
        score  = 1.0 if passed else 0.0
        note   = "no_keyword_check"
    else:
        kw_score   = len(found) / max(len(must_keywords), 1)
        forb_penalty = 0.5 * len(forb)
        score  = max(0.0, kw_score - forb_penalty)
        passed = len(found) >= max(1, len(must_keywords) // 2) and len(forb) == 0
        note   = f"found={found}, missing={missing}"

    return dict(
        keywords_found   = found,
        keywords_missing = missing,
        forbidden_found  = forb,
        chunk_count      = len(chunks),
        context_len      = len(context),
        score            = round(score, 2),
        passed           = passed,
        note             = note,
    )


async def run_rag_single(test: dict) -> RAGResult:
    """Chạy một RAG test case, gọi get_relevant_context thật."""
    try:
        from services.ai_logic import get_relevant_context
    except ImportError:
        # Fallback nếu chạy ngoài project context
        async def get_relevant_context(q, limit=5): 
            return f"[IMPORT ERROR — chạy từ thư mục gốc project] query={q}"

    start = time.perf_counter()
    try:
        context = await get_relevant_context(test["query"], limit=5)
        context = context or ""
    except Exception as e:
        context = f"[ERROR] {e}"
    latency_ms = int((time.perf_counter() - start) * 1000)

    scoring = _score_rag(
        context,
        test.get("must_keywords", []),
        test.get("must_not", []),
        test.get("expect_empty", False),
    )

    return RAGResult(
        test_id   = test["id"],
        category  = test["category"],
        query     = test["query"],
        context   = context,
        latency_ms= latency_ms,
        expect_empty = test.get("expect_empty", False),
        **scoring,
    )


async def benchmark_rag() -> list[RAGResult]:
    print("\n" + "─" * 60)
    print("  RAG PIPELINE BENCHMARK (get_relevant_context)")
    print("─" * 60)

    results = []
    for test in RAG_TEST_CASES:
        r = await run_rag_single(test)
        status = "✓" if r.passed else "✗"
        print(
            f"  [{status}] {r.test_id:<10} {r.latency_ms:>5}ms  "
            f"ctx={r.context_len:>5}chars  chunks={r.chunk_count}  {r.note}"
        )
        results.append(r)
    return results


def print_rag_summary(results: list[RAGResult]) -> None:
    total  = len(results)
    passed = sum(1 for r in results if r.passed)
    avg_lat = sum(r.latency_ms for r in results) / total if total else 0
    avg_ctx = sum(r.context_len for r in results) / total if total else 0
    avg_score = sum(r.score for r in results) / total if total else 0

    print("\n" + "=" * 60)
    print("RAG SUMMARY")
    print("=" * 60)
    print(f"  Passed:       {passed}/{total}")
    print(f"  Score TB:     {avg_score:.1%}")
    print(f"  Latency TB:   {avg_lat:.0f}ms")
    print(f"  Context TB:   {avg_ctx:.0f} chars/query")

    print("\n  Chi tiết từng case:")
    print(f"  {'ID':<12} {'Pass':>5} {'Score':>7} {'Lat':>6} {'Chunks':>7}  Ghi chú")
    print("  " + "-" * 58)
    for r in results:
        icon = "✓" if r.passed else "✗"
        print(
            f"  {r.test_id:<12} {icon:>5} {r.score:>6.0%} "
            f"{r.latency_ms:>5}ms {r.chunk_count:>6}    {r.note[:35]}"
        )

    # Cảnh báo cụ thể
    slow  = [r for r in results if r.latency_ms > 2000 and not r.expect_empty]
    empty = [r for r in results if not r.expect_empty and r.context_len < 50]
    if slow:
        print(f"\n  ⚠  RAG chậm (>2s): {[r.test_id for r in slow]}")
    if empty:
        print(f"  ⚠  Context trống với query quan trọng: {[r.test_id for r in empty]}")
        print("     → Kiểm tra lại vector DB hoặc embedding model")


# ── Scoring ──────────────────────────────────────────────────────────────────

def score_response(response: str, expected: str, check_type: str) -> dict:
    """
    Trả về {"correct": bool, "score": 0.0-1.0, "reason": str}
    """
    resp_lower = response.lower().strip()

    if check_type == "exact_number":
        numbers = re.findall(r"-?\d+(?:[.,]\d+)?", resp_lower)
        # Chuẩn hóa: "3,0" → "3"
        numbers = [n.replace(",", ".").rstrip("0").rstrip(".") for n in numbers]
        target  = expected.replace(",", ".").rstrip("0").rstrip(".")
        correct = target in numbers
        return {
            "correct": correct,
            "score":   1.0 if correct else 0.0,
            "reason":  f"Tìm {target} trong {numbers}" if not correct else "OK",
        }

    elif check_type == "keyword":
        correct = expected.lower() in resp_lower
        # Bonus: phát hiện tiếng Anh quá nhiều
        english = re.findall(r"\b[a-zA-Z]{4,}\b", response)
        total   = len(resp_lower.split())
        eng_ratio = len(english) / max(total, 1)
        score = 1.0 if correct else 0.0
        if eng_ratio > 0.2:
            score = max(0.0, score - 0.3)
        return {
            "correct": correct,
            "score":   round(score, 2),
            "reason":  f"keyword={'found' if correct else 'missing'}, eng_ratio={eng_ratio:.0%}",
        }

    elif check_type == "lang_and_number":
        numbers  = re.findall(r"-?\d+(?:[.,]\d+)?", resp_lower)
        num_ok   = expected in numbers
        english  = re.findall(r"\b[a-zA-Z]{4,}\b", response)
        eng_ratio = len(english) / max(len(resp_lower.split()), 1)
        lang_ok  = eng_ratio < 0.15
        score    = (0.6 if num_ok else 0.0) + (0.4 if lang_ok else 0.0)
        return {
            "correct": num_ok and lang_ok,
            "score":   round(score, 2),
            "reason":  f"number={'ok' if num_ok else 'wrong'}, lang={'vi' if lang_ok else f'eng {eng_ratio:.0%}'}",
        }

    return {"correct": False, "score": 0.0, "reason": "unknown check_type"}


# ── Runner ───────────────────────────────────────────────────────────────────

@dataclass
class TestResult:
    model:           str
    test_id:         str
    category:        str
    prompt:          str
    response:        str
    correct:         bool
    score:           float
    reason:          str
    latency_ms:      int          # thời gian LLM (không gồm RAG)
    tokens_out:      int = 0
    rag_used:        bool = False  # có inject RAG context vào prompt không
    rag_context_len: int = 0       # độ dài context RAG được inject
    rag_latency_ms:  int = 0       # thời gian riêng của RAG lookup


async def run_single(
    client: ollama.AsyncClient,
    model: str,
    test: dict,
    use_rag: bool = False,        # True = inject RAG context vào prompt trước khi gọi LLM
) -> TestResult:
    rag_context    = ""
    rag_latency_ms = 0

    # ── Lấy RAG context nếu cần ──────────────────────────────────────────────
    if use_rag:
        try:
            from services.ai_logic import get_relevant_context
            t0          = time.perf_counter()
            rag_context = await get_relevant_context(test["prompt"], limit=3) or ""
            rag_latency_ms = int((time.perf_counter() - t0) * 1000)
        except ImportError:
            rag_context = ""  # chạy ngoài project → bỏ qua

    # ── Build prompt (có hoặc không có RAG context) ───────────────────────────
    if rag_context:
        augmented_prompt = (
            f"Tài liệu tham khảo:\n{rag_context}\n\n"
            f"Câu hỏi: {test['prompt']}"
        )
    else:
        augmented_prompt = test["prompt"]

    # ── Gọi LLM ──────────────────────────────────────────────────────────────
    start = time.perf_counter()
    try:
        resp = await client.chat(
            model=model,
            messages=[{"role": "user", "content": augmented_prompt}],
            options={
                "temperature": 0.1,
                "num_predict": 256,
                "repeat_penalty": 1.2,
            },
        )
        elapsed_ms = int((time.perf_counter() - start) * 1000)
        response   = resp["message"]["content"].strip()
        tokens_out = resp.get("eval_count", 0)

    except Exception as e:
        elapsed_ms = int((time.perf_counter() - start) * 1000)
        response   = f"[ERROR] {e}"
        tokens_out = 0

    scoring = score_response(response, test["expected"], test["check_type"])

    return TestResult(
        model          = model,
        test_id        = test["id"],
        category       = test["category"],
        prompt         = test["prompt"],
        response       = response,
        correct        = scoring["correct"],
        score          = scoring["score"],
        reason         = scoring["reason"],
        latency_ms     = elapsed_ms,
        tokens_out     = tokens_out,
        rag_used       = use_rag,
        rag_context_len= len(rag_context),
        rag_latency_ms = rag_latency_ms,
    )


async def benchmark_model(
    client: ollama.AsyncClient,
    model: str,
    use_rag: bool = False,
) -> list[TestResult]:
    label = f"{model}" + (" [+RAG]" if use_rag else "")
    print(f"\n  Đang test {label}...")
    results = []
    for test in TEST_CASES:
        r = await run_single(client, model, test, use_rag=use_rag)
        status = "✓" if r.correct else "✗"
        rag_info = f"  rag={r.rag_context_len}c+{r.rag_latency_ms}ms" if use_rag else ""
        print(f"    [{status}] {r.test_id:<12} {r.latency_ms:>5}ms{rag_info}  {r.reason}")
        results.append(r)
    return results


# ── Summary ──────────────────────────────────────────────────────────────────

def summarize(all_results: dict[str, list[TestResult]]) -> dict:
    summary = {}
    for key, results in all_results.items():
        by_cat: dict[str, list] = {}
        for r in results:
            by_cat.setdefault(r.category, []).append(r)

        total_score    = sum(r.score for r in results)
        total_tests    = len(results)
        accuracy       = total_score / total_tests if total_tests else 0
        avg_latency    = sum(r.latency_ms for r in results) / total_tests if total_tests else 0
        avg_rag_lat    = sum(r.rag_latency_ms for r in results) / total_tests if total_tests else 0
        correct_count  = sum(1 for r in results if r.correct)
        rag_used       = any(r.rag_used for r in results)

        cat_scores = {
            cat: {
                "score":   round(sum(r.score for r in rs) / len(rs), 2),
                "correct": sum(1 for r in rs if r.correct),
                "total":   len(rs),
            }
            for cat, rs in by_cat.items()
        }

        summary[key] = {
            "accuracy":        round(accuracy, 3),
            "correct":         correct_count,
            "total":           total_tests,
            "avg_latency_ms":  round(avg_latency),
            "avg_rag_lat_ms":  round(avg_rag_lat) if rag_used else None,
            "rag_used":        rag_used,
            "by_category":     cat_scores,
        }
    return summary


def print_summary(summary: dict, rag_results: list[RAGResult] | None = None) -> None:
    print("\n" + "=" * 70)
    print("KẾT QUẢ TỔNG HỢP — MODEL BENCHMARK")
    print("=" * 70)

    keys  = list(summary.keys())
    col_w = max(22, max(len(k) for k in keys) + 2)
    print(f"\n{'Model (key)':<{col_w}} {'Accuracy':>10} {'Đúng/Tổng':>12} {'LLM lat':>10} {'RAG lat':>10}")
    print("-" * (col_w + 44))

    ranked = sorted(summary.items(), key=lambda x: x[1]["accuracy"], reverse=True)
    for rank, (key, s) in enumerate(ranked, 1):
        medal   = ["", "★ ", "  ", "  "][min(rank, 3)]
        rag_lat = f"{s['avg_rag_lat_ms']}ms" if s["avg_rag_lat_ms"] is not None else "—"
        print(
            f"{medal}{key:<{col_w - 2}} "
            f"{s['accuracy']:>9.1%} "
            f"{s['correct']:>5}/{s['total']:<5} "
            f"{s['avg_latency_ms']:>7}ms "
            f"{rag_lat:>10}"
        )

    # Bảng delta: model không RAG vs có RAG
    base_keys = [k for k in keys if not k.endswith("+rag")]
    rag_keys  = [k for k in keys if k.endswith("+rag")]
    if base_keys and rag_keys:
        print("\n  📊 Delta khi bật RAG (accuracy +RAG  vs  không RAG):")
        for bk in base_keys:
            rk = bk + "+rag"
            if rk in summary:
                delta = summary[rk]["accuracy"] - summary[bk]["accuracy"]
                sign  = "+" if delta >= 0 else ""
                print(f"     {bk}: {sign}{delta:.1%}")

    # Per category
    print("\nĐiểm theo danh mục:")
    all_cats = sorted({cat for s in summary.values() for cat in s["by_category"]})
    header   = f"{'Danh mục':<20}" + "".join(f"{k[:13]:>16}" for k in keys)
    print(header)
    print("-" * len(header))
    for cat in all_cats:
        row = f"{cat:<20}"
        for key in keys:
            cs = summary[key]["by_category"].get(cat)
            row += f"  {cs['correct']}/{cs['total']} ({cs['score']:.0%})" if cs else f"{'—':>15}"
        print(row)

    print("\n★ = model tốt nhất | +RAG = chạy cùng RAG pipeline thật")

    if rag_results:
        print_rag_summary(rag_results)


# ── Main ─────────────────────────────────────────────────────────────────────

async def main():
    parser = argparse.ArgumentParser()
    parser.add_argument(
        "--models", default=None,
        help="Danh sách model cách nhau bởi dấu phẩy. Mặc định: tất cả LLM đã pull",
    )
    parser.add_argument("--output", default=None, help="Lưu kết quả JSON ra file")
    parser.add_argument(
        "--host", default=os.getenv("OLLAMA_HOST", "http://localhost:11434"),
        help="Ollama host",
    )
    parser.add_argument(
        "--sbert-path", default=None,
        help=(
            "Đường dẫn local tới vietnamese-sbert cho RAG. "
            "Mặc định: tự dò theo OS (Windows=D:\\...\\vietnamese-sbert, "
            "Linux/Docker=/app/AI_Models/vietnamese-sbert)"
        ),
    )
    parser.add_argument(
        "--db-url", default=None,
        help="PostgreSQL URL cho RAG. Mặc định: đọc từ env VECTOR_DB_URL",
    )
    parser.add_argument(
        "--skip-rag", action="store_true",
        help="Bỏ qua RAG benchmark, chỉ test model thuần",
    )
    parser.add_argument(
        "--rag-only", action="store_true",
        help="Chỉ chạy RAG benchmark, không test model",
    )
    parser.add_argument(
        "--with-rag", action="store_true",
        help="Chạy mỗi model 2 lần: không RAG và có RAG, để so sánh delta",
    )
    args = parser.parse_args()

    # ── Resolve SBERT path theo môi trường ───────────────────────────────────
    # Thứ tự ưu tiên:
    #   1. --sbert-path argument
    #   2. Env MODEL_LOCAL_PATH
    #   3. Tự dò: thử Windows path trước, rồi Linux/Docker
    _CANDIDATE_PATHS = [
        args.sbert_path,
        os.getenv("MODEL_LOCAL_PATH"),
        # Windows local dev — điều chỉnh nếu project nằm ở thư mục khác
        os.path.join(os.path.dirname(os.path.abspath(__file__)),
                     "AI_Models", "vietnamese-sbert"),
        r"D:\DACNTT\backend\ai-service\AI_Models\vietnamese-sbert",
        "/app/AI_Models/vietnamese-sbert",          # Docker / Linux
    ]
    sbert_path = next(
        (p for p in _CANDIDATE_PATHS if p and os.path.isdir(p)),
        None,
    )
    if sbert_path:
        os.environ["MODEL_LOCAL_PATH"] = sbert_path
        print(f"✓ SBERT path: {sbert_path}")
    else:
        print("⚠  Không tìm thấy vietnamese-sbert trên disk.")
        print("   RAG benchmark sẽ bị skip tự động.")
        print("   Truyền đường dẫn đúng qua: --sbert-path <path>")
        if not args.skip_rag and not args.rag_only:
            print("   Tiếp tục benchmark model mà không có RAG...\n")
        args.skip_rag = True   # tự động skip RAG nếu không có model

    # ── Resolve DB URL ────────────────────────────────────────────────────────
    db_url = args.db_url or os.getenv("VECTOR_DB_URL")
    if not db_url and not args.skip_rag:
        print("⚠  VECTOR_DB_URL chưa được set.")
        print("   Truyền qua --db-url hoặc set env VECTOR_DB_URL")
        print("   Ví dụ: --db-url postgresql://user:pass@localhost:5432/eduai\n")
        args.skip_rag = True
    elif db_url:
        os.environ["VECTOR_DB_URL"] = db_url

    client = ollama.AsyncClient(host=args.host)

    # ── Danh sách keyword nhận biết embedding model — không phải LLM ─────────
    _EMBED_PATTERNS = ["embed", "nomic", "bge-", "e5-", "gte-", "minilm", "sentence-t"]

    def _is_embed(name: str) -> bool:
        n = name.lower()
        return any(p in n for p in _EMBED_PATTERNS)

    # ── RAG-only mode ─────────────────────────────────────────────────────────
    if args.rag_only:
        rag_results = await benchmark_rag()
        print_rag_summary(rag_results)
        if args.output:
            with open(args.output, "w", encoding="utf-8") as f:
                json.dump({"rag": [asdict(r) for r in rag_results]},
                          f, ensure_ascii=False, indent=2)
            print(f"\nKết quả → {args.output}")
        return

    # ── Lấy và lọc danh sách model ───────────────────────────────────────────
    if args.models:
        raw_models = [m.strip() for m in args.models.split(",")]
    else:
        resp       = await client.list()
        raw_models = [m["model"] for m in resp.get("models", [])]

    skipped = [m for m in raw_models if _is_embed(m)]
    models  = [m for m in raw_models if not _is_embed(m)]

    if skipped:
        print(f"⚠  Bỏ qua {len(skipped)} embedding model: {', '.join(skipped)}")
    if not models:
        print("Không tìm thấy LLM nào. Chạy: ollama pull qwen2.5:3b")
        return

    run_rag = not args.skip_rag
    print(f"\nSẽ benchmark {len(models)} LLM: {', '.join(models)}")
    print(f"Số LLM test case:  {len(TEST_CASES)}")
    print(f"Số RAG test case:  {len(RAG_TEST_CASES) if run_rag else 0} {'(skip)' if not run_rag else ''}")
    if args.with_rag:
        print("Mode: mỗi model chạy 2 lượt (không RAG + có RAG inject vào prompt)")

    # ── Chạy model benchmark ──────────────────────────────────────────────────
    all_results: dict[str, list[TestResult]] = {}
    for model in models:
        all_results[model] = await benchmark_model(client, model, use_rag=False)
        if args.with_rag:
            all_results[f"{model}+rag"] = await benchmark_model(client, model, use_rag=True)

    summary = summarize(all_results)

    # ── Chạy RAG benchmark ────────────────────────────────────────────────────
    rag_results = None
    if run_rag:
        rag_results = await benchmark_rag()

    print_summary(summary, rag_results)

    # ── Lưu kết quả ──────────────────────────────────────────────────────────
    if args.output:
        output = {
            "summary":      summary,
            "model_details": {k: [asdict(r) for r in v] for k, v in all_results.items()},
            "rag_details":  [asdict(r) for r in rag_results] if rag_results else [],
        }
        with open(args.output, "w", encoding="utf-8") as f:
            json.dump(output, f, ensure_ascii=False, indent=2)
        print(f"\nKết quả chi tiết → {args.output}")


if __name__ == "__main__":
    asyncio.run(main())