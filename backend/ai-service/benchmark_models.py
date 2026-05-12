"""
benchmark_models.py
-------------------
So sánh qwen2.5:3b với các mô hình khác trên task Toán THCS tiếng Việt.

Chạy:
    python benchmark_models.py                    # so sánh tất cả model đã pull
    python benchmark_models.py --models qwen2.5:3b,gemma2:2b
    python benchmark_models.py --output results.json
"""

import argparse
import asyncio
import json
import time
import re
import os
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
        "prompt": "Tính 15 x 24.",
        "expected": "360",
        "check_type": "exact_number",
    },
]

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
    model:      str
    test_id:    str
    category:   str
    prompt:     str
    response:   str
    correct:    bool
    score:      float
    reason:     str
    latency_ms: int
    tokens_out: int = 0


async def run_single(
    client: ollama.AsyncClient,
    model: str,
    test: dict,
) -> TestResult:
    start = time.perf_counter()
    try:
        resp = await client.chat(
            model=model,
            messages=[{"role": "user", "content": test["prompt"]}],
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
        model      = model,
        test_id    = test["id"],
        category   = test["category"],
        prompt     = test["prompt"],
        response   = response,
        correct    = scoring["correct"],
        score      = scoring["score"],
        reason     = scoring["reason"],
        latency_ms = elapsed_ms,
        tokens_out = tokens_out,
    )


async def benchmark_model(
    client: ollama.AsyncClient,
    model: str,
) -> list[TestResult]:
    print(f"\n  Đang test {model}...")
    results = []
    for test in TEST_CASES:
        r = await run_single(client, model, test)
        status = "✓" if r.correct else "✗"
        print(f"    [{status}] {r.test_id:<12} {r.latency_ms:>5}ms  {r.reason}")
        results.append(r)
    return results


# ── Summary ──────────────────────────────────────────────────────────────────

def summarize(all_results: dict[str, list[TestResult]]) -> dict:
    summary = {}
    for model, results in all_results.items():
        by_cat: dict[str, list] = {}
        for r in results:
            by_cat.setdefault(r.category, []).append(r)

        total_score   = sum(r.score for r in results)
        total_tests   = len(results)
        accuracy      = total_score / total_tests if total_tests else 0
        avg_latency   = sum(r.latency_ms for r in results) / total_tests if total_tests else 0
        correct_count = sum(1 for r in results if r.correct)

        cat_scores = {
            cat: {
                "score":   round(sum(r.score for r in rs) / len(rs), 2),
                "correct": sum(1 for r in rs if r.correct),
                "total":   len(rs),
            }
            for cat, rs in by_cat.items()
        }

        summary[model] = {
            "accuracy":      round(accuracy, 3),
            "correct":       correct_count,
            "total":         total_tests,
            "avg_latency_ms": round(avg_latency),
            "by_category":   cat_scores,
        }
    return summary


def print_summary(summary: dict) -> None:
    print("\n" + "=" * 70)
    print("KẾT QUẢ TỔNG HỢP")
    print("=" * 70)

    # Header
    models = list(summary.keys())
    col_w  = max(20, max(len(m) for m in models) + 2)
    print(f"\n{'Model':<{col_w}} {'Accuracy':>10} {'Đúng/Tổng':>12} {'Latency TB':>12}")
    print("-" * (col_w + 36))

    # Sort by accuracy
    ranked = sorted(summary.items(), key=lambda x: x[1]["accuracy"], reverse=True)
    for rank, (model, s) in enumerate(ranked, 1):
        medal = ["", "★ ", "  ", "  "][min(rank, 3)]
        print(
            f"{medal}{model:<{col_w - 2}} "
            f"{s['accuracy']:>9.1%} "
            f"{s['correct']:>5}/{s['total']:<5} "
            f"{s['avg_latency_ms']:>8}ms"
        )

    # Per category
    print("\nĐiểm theo danh mục:")
    all_cats = sorted({
        cat
        for s in summary.values()
        for cat in s["by_category"]
    })
    header = f"{'Danh mục':<18}" + "".join(f"{m[:12]:>14}" for m in models)
    print(header)
    print("-" * len(header))
    for cat in all_cats:
        row = f"{cat:<18}"
        for model in models:
            cs = summary[model]["by_category"].get(cat)
            if cs:
                row += f"  {cs['correct']}/{cs['total']} ({cs['score']:.0%})"
            else:
                row += f"{'—':>14}"
        print(row)

    print("\n★ = mô hình tốt nhất cho use case này")


# ── Main ─────────────────────────────────────────────────────────────────────

async def main():
    parser = argparse.ArgumentParser()
    parser.add_argument(
        "--models",
        default=None,
        help="Danh sách model cách nhau bởi dấu phẩy. Mặc định: tất cả model đã pull",
    )
    parser.add_argument("--output", default=None, help="Lưu kết quả JSON ra file")
    parser.add_argument(
        "--host",
        default=os.getenv("OLLAMA_HOST", "http://localhost:11434"),
        help="Ollama host",
    )
    args = parser.parse_args()

    client = ollama.AsyncClient(host=args.host)

    # Lấy danh sách model
    if args.models:
        models = [m.strip() for m in args.models.split(",")]
    else:
        resp   = await client.list()
        models = [m["model"] for m in resp.get("models", [])]
        if not models:
            print("Không tìm thấy model nào. Chạy: ollama pull <model>")
            return

    print(f"Sẽ benchmark {len(models)} model: {', '.join(models)}")
    print(f"Số test case: {len(TEST_CASES)}")

    all_results: dict[str, list[TestResult]] = {}
    for model in models:
        all_results[model] = await benchmark_model(client, model)

    summary = summarize(all_results)
    print_summary(summary)

    # Lưu kết quả chi tiết
    if args.output:
        output = {
            "summary": summary,
            "details": {
                model: [asdict(r) for r in results]
                for model, results in all_results.items()
            },
        }
        with open(args.output, "w", encoding="utf-8") as f:
            json.dump(output, f, ensure_ascii=False, indent=2)
        print(f"\nKết quả chi tiết → {args.output}")


if __name__ == "__main__":
    asyncio.run(main())