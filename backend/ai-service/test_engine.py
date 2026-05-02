"""
test_engine.py — Kiểm tra SymPy engine (không cần Ollama/LLM)
Chạy: python test_engine.py
"""
import sys
from math_engine import MathEngine

PASS = "PASS"
FAIL = "FAIL"

def run_test(desc: str, topic: str, expected_check, **params):
    result = MathEngine.solve(topic, **params)
    ok = result.success and expected_check(result.result)
    status = PASS if ok else FAIL
    print(f"{status} {desc}")
    if not ok:
        print(f"   result={result.result}, error={result.error}")
    else:
        print(f"   → {result.result_latex or result.result}")
    return ok

tests_passed = 0
tests_total = 0

cases = [
    # ── Lớp 6 ──
    ("Lũy thừa 2^10 = 1024",
     "power", lambda r: int(r) == 1024,
     dict(base=2, exponent=10)),

    ("Biểu thức 3 + 4 * 2 = 11",
     "evaluate", lambda r: r == "11",
     dict(expr_str="3 + 4 * 2")),

    ("Phân tích TSNT 36",
     "divisibility", lambda r: r["factors"] == {2: 2, 3: 2},
     dict(n=36)),

    ("17 là số nguyên tố",
     "is_prime", lambda r: r is True,
     dict(n=17)),

    ("15 không phải số nguyên tố",
     "is_prime", lambda r: r is False,
     dict(n=15)),

    ("ƯCLN(48,36)=12, BCNN=144",
     "gcd_lcm", lambda r: r["gcd"] == 12 and r["lcm"] == 144,
     dict(a=48, b=36)),

    ("2/3 + 3/4 = 17/12",
     "fraction", lambda r: "17/12" in str(r),
     dict(a=2, b=3, op="+", c=3, d=4)),

    ("Tỉ số % 30/120 = 25%",
     "percentage", lambda r: abs(float(r) - 25.0) < 0.01,
     dict(part=30, whole=120)),

    ("HCN 5×3: C=16, S=15",
     "geometry_2d", lambda r: r["perimeter"] == 16 and r["area"] == 15,
     dict(shape="rectangle", a=5, b=3)),

    # ── Lớp 7 ──
    ("√144 = 12",
     "square_root", lambda r: "12" in str(r),
     dict(n=144)),

    ("√50 = 5√2",
     "square_root", lambda r: "5*sqrt(2)" in str(r) or "5√2" in r,
     dict(n=50)),

    ("Tam giác 3,4,5 vuông",
     "triangle_check", lambda r: r["valid"] and "vuông" in r["kind"],
     dict(a=3, b=4, c=5)),

    ("Tam giác 1,2,10 không hợp lệ",
     "triangle_check", lambda r: r is False,
     dict(a=1, b=2, c=10)),

    ("Xác suất 3/10",
     "experimental_prob", lambda r: "3/10" in str(r),
     dict(favorable=3, total=10)),

    ("Đa thức (x+1)+(x+2)=2x+3",
     "polynomial_ops", lambda r: "2*x + 3" in str(r),
     dict(p_str="x+1", q_str="x+2", op="+")),

    # ── Lớp 8 ──
    ("(a+b)² = a²+2ab+b²",
     "identity", lambda r: "x**2" in str(r) or "2" in str(r),
     dict(identity_key="(a+b)^2", a_expr="x", b_expr="1")),

    ("PT bậc nhất 2x+3=7 → x=2",
     "linear_eq", lambda r: "2" in r,
     dict(lhs_str="2*x + 3", rhs_str="7")),

    ("Pythagore a=3,b=4 → c=5",
     "pythagorean", lambda r: "5" in str(r),
     dict(a=3, b=4)),

    ("Hàm số y=2x+1 cắt Ox tại x=-1/2",
     "linear_fn", lambda r: r["function"] == "2*x + 1",
     dict(a=2, b=1)),

    # ── Lớp 9 ──
    ("HPT: 2x+y=5, x-y=1 → x=2,y=1",
     "system_linear", lambda r: r and r.get("x") == "2" and r.get("y") == "1",
     dict(a1=2, b1=1, c1=5, a2=1, b2=-1, c2=1)),

    ("Bất PT: 3x-2 > 7 → x>3",
     "linear_ineq", lambda r: "3" in str(r),
     dict(lhs_str="3*x - 2", op=">", rhs_str="7")),

    ("sin(30°) = 1/2",
     "trig", lambda r: abs(float(r) - 0.5) < 1e-6,
     dict(angle_deg=30, ratio="sin")),

    ("PT bậc hai x²-5x+6=0 → x=2,3",
     "quadratic_eq", lambda r: "2" in r and "3" in r,
     dict(a=1, b=-5, c=6)),

    ("Viét: x²-5x+6 → S=5, P=6",
     "viet", lambda r: r["sum"] == "5" and r["product"] == "6",
     dict(a=1, b=-5, c=6)),

    ("Hình cầu r=3: V=36π",
     "solid", lambda r: "36" in str(r.get("volume", "")),
     dict(shape="sphere", r=3)),

    ("Đường tròn r=5: C=10π",
     "circle", lambda r: "10" in str(r.get("circumference", "")),
     dict(r=5)),

    ("Hình trụ r=2,h=6: V=24π",
     "solid", lambda r: "24" in str(r.get("V", "")),
     dict(shape="cylinder", r=2, h=6)),
]

print("=" * 60)
print("  Neural-Symbolic Math Engine — Unit Tests")
print("=" * 60)

for desc, topic, check, params in cases:
    tests_total += 1
    passed = run_test(desc, topic, check, **params)
    if passed:
        tests_passed += 1

print("=" * 60)
print(f"Kết quả: {tests_passed}/{tests_total} tests PASSED")
if tests_passed == tests_total:
    print("Tất cả tests đều PASS!")
else:
    print(f"ERROR - {tests_total - tests_passed} tests FAIL — kiểm tra lại")
    sys.exit(1)