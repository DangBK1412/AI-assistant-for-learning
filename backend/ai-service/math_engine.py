from __future__ import annotations
import re
import math
from fractions import Fraction
from typing import Any, Dict, List, Optional, Tuple, Union
from dataclasses import dataclass, field

try:
    import sympy as sp
    from sympy import (
        symbols, Integer, Rational, Float, sqrt, cbrt, Abs,
        factorint, isprime, gcd, lcm, Mod,
        solve, solve_linear_system, linsolve, nonlinsolve,
        expand, factor, simplify, cancel, apart,
        diff, integrate,
        Matrix,
        pi, E, oo, zoo,
        sin, cos, tan, asin, acos, atan, atan2,
        Eq, Ne, Lt, Le, Gt, Ge,
        And, Or,
        Poly, div, gcd as poly_gcd,
        latex,
        N,
        Piecewise,
        ceiling, floor,
        log,
        Symbol,
        preorder_traversal,
        UnevaluatedExpr,
    )
    from sympy.solvers.inequalities import solve_univariate_inequality, reduce_inequalities
    from sympy.geometry import (
        Point, Line, Segment, Triangle, Circle,
        Polygon, RegularPolygon,
    )
    from sympy.stats import Die, Coin, P, E as ExpVal, density
    SYMPY_OK = True
except ImportError:
    SYMPY_OK = False
    print("SymPy chưa được cài. Chạy: pip install sympy")


# ─────────────────────────────────────────────
# Kiểu trả về chuẩn
# ─────────────────────────────────────────────
@dataclass
class SolverResult:
    success: bool
    topic: str
    result: Any                        # giá trị kết quả (number / list / dict)
    result_latex: str = ""             # LaTeX của kết quả
    steps: List[Dict[str, str]] = field(default_factory=list)
    error: str = ""

    def to_dict(self) -> Dict:
        return {
            "success": self.success,
            "topic": self.topic,
            "result": self.result,
            "result_latex": self.result_latex,
            "steps": self.steps,
            "error": self.error,
        }


def _step(title: str, content: str, latex_expr: str = "") -> Dict[str, str]:
    return {"title": title, "content": content, "latex": latex_expr}


def _latex(expr) -> str:
    try:
        return latex(expr)
    except Exception:
        return str(expr)


# ═══════════════════════════════════════════════════════════════
# LỚP 6
# ═══════════════════════════════════════════════════════════════

class Grade6Solvers:
    """Lớp 6: Số tự nhiên, Số nguyên, Phân số, Số thập phân, Hình học phẳng cơ bản"""

    # ── Lũy thừa với số mũ tự nhiên ──
    @staticmethod
    def power(base: int, exponent: int) -> SolverResult:
        result = Integer(base) ** exponent
        steps = [
            _step("Xác định cơ số và số mũ",
                  f"Cơ số: {base}, Số mũ: {exponent}",
                  f"{base}^{{{exponent}}}"),
            _step("Tính lũy thừa",
                  f"{base}^{exponent} = " + " × ".join([str(base)] * exponent) if exponent <= 6
                  else f"{base}^{exponent}",
                  _latex(result)),
        ]
        return SolverResult(True, "Lũy thừa với số mũ tự nhiên",
                            int(result), _latex(result), steps)

    # ── Thứ tự thực hiện phép tính ──
    @staticmethod
    def evaluate_expression(expr_str: str) -> SolverResult:
        """Tính giá trị biểu thức số (hỗ trợ +,-,*,/,^,ngoặc)"""
        try:
            # Thay ^ bằng ** cho Python/SymPy
            safe_expr = expr_str.replace("^", "**")
            result = sp.sympify(safe_expr)
            steps = [
                _step("Biểu thức ban đầu", expr_str, expr_str),
                _step("Áp dụng thứ tự: ngoặc → lũy thừa → × / → + −",
                      f"= {result}", _latex(result)),
            ]
            return SolverResult(True, "Thứ tự thực hiện phép tính",
                                str(result), _latex(result), steps)
        except Exception as e:
            return SolverResult(False, "Thứ tự thực hiện phép tính",
                                None, error=str(e))

    # ── Chia hết, ước, bội ──
    @staticmethod
    def divisibility(n: int) -> SolverResult:
        factors = factorint(n)
        divisors = sp.divisors(n)
        steps = [
            _step("Phân tích thừa số nguyên tố",
                  " × ".join(f"{p}^{e}" if e > 1 else str(p)
                             for p, e in factors.items()),
                  " \\cdot ".join(f"{p}^{{{e}}}" if e > 1 else str(p)
                                 for p, e in factors.items())),
            _step("Các ước của số",
                  f"Ước({n}) = {{{', '.join(map(str, divisors))}}}",
                  ""),
        ]
        return SolverResult(True, "Chia hết và ước số",
                            {"factors": factors, "divisors": list(divisors)},
                            "", steps)

    # ── Số nguyên tố ──
    @staticmethod
    def is_prime(n: int) -> SolverResult:
        prime = isprime(n)
        if prime:
            desc = f"{n} là số nguyên tố vì chỉ có ước là 1 và chính nó."
        else:
            factors = factorint(n)
            desc = (f"{n} không phải số nguyên tố. "
                    f"Phân tích: " +
                    " × ".join(f"{p}^{e}" if e > 1 else str(p)
                               for p, e in factors.items()))
        steps = [_step("Kiểm tra số nguyên tố", desc, "")]
        return SolverResult(True, "Số nguyên tố", prime, "", steps)

    # ── UCLN & BCNN ──
    @staticmethod
    def gcd_lcm(a: int, b: int) -> SolverResult:
        g = math.gcd(a, b)
        l = (a * b) // g
        fa, fb = factorint(a), factorint(b)
        steps = [
            _step("Phân tích thừa số nguyên tố",
                  f"{a} = " + " × ".join(f"{p}^{e}" for p, e in fa.items()) +
                  f"\n{b} = " + " × ".join(f"{p}^{e}" for p, e in fb.items()), ""),
            _step("ƯCLN", f"ƯCLN({a}, {b}) = {g}",
                  f"\\gcd({a},{b}) = {g}"),
            _step("BCNN", f"BCNN({a}, {b}) = {l}",
                  f"\\text{{lcm}}({a},{b}) = {l}"),
        ]
        return SolverResult(True, "ƯCLN và BCNN",
                            {"gcd": g, "lcm": l}, "", steps)
        
    @staticmethod
    def set_operations(
        set_a: list = None,
        set_b: list = None,
        given_intersection: list = None,
        given_union: list = None,
    ) -> SolverResult:

        def fmt(s):
            return "{" + ", ".join(map(str, s)) + "}" if s else "∅"

        if set_a is not None and set_b is not None:
            A, B = set(set_a), set(set_b)
            intersection = sorted(A & B)
            union = sorted(A | B)
            difference_ab = sorted(A - B)
            difference_ba = sorted(B - A)

            steps = [
                _step("Tập hợp A và B",
                    f"A = {fmt(sorted(A))}\nB = {fmt(sorted(B))}",
                    f"A = {fmt(sorted(A))}, B = {fmt(sorted(B))}"),
                _step("Giao A∩B — phần tử thuộc cả A lẫn B",
                    f"A∩B = {fmt(intersection)}",
                    f"A cap B = {fmt(intersection)}"),
                _step("Số phần tử của A∩B",
                    f"|A∩B| = {len(intersection)}",
                    f"|A cap B| = {len(intersection)}"),
                _step("Hợp A∪B — phần tử thuộc A hoặc B",
                    f"A∪B = {fmt(union)}",
                    f"A cup B = {fmt(union)}"),
                _step("Hiệu A\\B",
                    f"A\\B = {fmt(difference_ab)}",
                    f"A setminus B = {fmt(difference_ab)}"),
            ]
            result = {
                "intersection": intersection,
                "union": union,
                "difference_ab": difference_ab,
                "difference_ba": difference_ba,
                "intersection_size": len(intersection),
                "union_size": len(union),
            }

        elif given_intersection is not None and given_union is not None:
            I = set(given_intersection)
            U = set(given_union)
            valid = I.issubset(U)
            valid_text = "Hợp lệ" if valid else "Không hợp lệ"
            symbol = "checkmark" if valid else "times"

            steps = [
                _step("Dữ liệu đã cho",
                    f"A∩B = {fmt(sorted(I))}\nA∪B = {fmt(sorted(U))}", ""),
                _step("Kiểm tra tính hợp lệ (A∩B ⊆ A∪B)",
                    valid_text,
                    f"A cap B subseteq A cup B: {symbol}"),
                _step("Số phần tử",
                    f"|A∩B| = {len(I)}, |A∪B| = {len(U)}", ""),
            ]
            result = {
                "given_intersection": sorted(I),
                "given_union": sorted(U),
                "is_valid": valid,
                "intersection_size": len(I),
                "union_size": len(U),
            }

        else:
            return SolverResult(False, "set_operations", None,
                                error="Cần cung cấp set_a+set_b hoặc given_intersection+given_union")

        return SolverResult(True, "Tập hợp", result, "", steps)

    # ── Phân số: rút gọn, quy đồng, các phép tính ──
    @staticmethod
    def fraction_ops(a: int, b: int, op: str, c: int, d: int) -> SolverResult:
        """op in {'+', '-', '*', '/'}"""
        p, q = Rational(a, b), Rational(c, d)
        ops = {'+': p + q, '-': p - q, '*': p * q, '/': p / q}
        if op not in ops:
            return SolverResult(False, "Phân số", None, error="Phép tính không hợp lệ")
        result = ops[op]
        steps = [
            _step("Biểu thức", f"{a}/{b} {op} {c}/{d}",
                  f"\\frac{{{a}}}{{{b}}} {op} \\frac{{{c}}}{{{d}}}"),
            _step("Kết quả", str(result), _latex(result)),
        ]
        return SolverResult(True, "Các phép tính với phân số",
                            str(result), _latex(result), steps)

    # ── Tỉ số phần trăm ──
    @staticmethod
    def percentage(part: float, whole: float) -> SolverResult:
        pct = Rational(int(part * 1000), int(whole * 1000)) * 100
        steps = [
            _step("Tỉ số phần trăm",
                  f"{part} / {whole} × 100%",
                  f"\\frac{{{part}}}{{{whole}}} \\times 100\\%"),
            _step("Kết quả", f"= {float(pct):.4g}%", f"\\approx {float(pct):.4g}\\%"),
        ]
        return SolverResult(True, "Tỉ số phần trăm",
                            float(pct), f"{float(pct):.4g}\\%", steps)

    # ── Hình học: chu vi & diện tích ──
    @staticmethod
    def geometry_2d(shape: str, **params) -> SolverResult:
        """
        shape: 'rectangle', 'square', 'triangle_equilateral',
               'circle', 'rhombus', 'parallelogram', 'trapezoid'
        """
        shape = shape.lower()
        steps = []
        if shape == "rectangle":
            a, b = params.get("a", 0), params.get("b", 0)
            C = 2 * (a + b)
            S = a * b
            steps = [
                _step("Chu vi", f"C = 2(a + b) = 2({a} + {b}) = {C}",
                      f"C = 2({a}+{b}) = {C}"),
                _step("Diện tích", f"S = a × b = {a} × {b} = {S}",
                      f"S = {a} \\times {b} = {S}"),
            ]
            result = {"perimeter": C, "area": S}
        elif shape == "square":
            a = params.get("a", 0)
            C, S = 4 * a, a ** 2
            steps = [_step("Chu vi", f"C = 4a = {C}", f"C=4 \\times {a}={C}"),
                     _step("Diện tích", f"S = a² = {S}", f"S={a}^2={S}")]
            result = {"perimeter": C, "area": S}
        elif shape == "circle":
            r = params.get("r", 0)
            C = float(2 * math.pi * r)
            S = float(math.pi * r ** 2)
            steps = [_step("Chu vi", f"C = 2πr ≈ {C:.4g}", f"C = 2\\pi \\times {r} \\approx {C:.4g}"),
                     _step("Diện tích", f"S = πr² ≈ {S:.4g}", f"S = \\pi \\times {r}^2 \\approx {S:.4g}")]
            result = {"perimeter": round(C, 6), "area": round(S, 6)}
        elif shape == "triangle_equilateral":
            a = params.get("a", 0)
            C = 3 * a
            S = float((math.sqrt(3) / 4) * a ** 2)
            steps = [_step("Chu vi", f"C = 3a = {C}", f"C = 3 \\times {a} = {C}"),
                     _step("Diện tích", f"S = (√3/4)a² ≈ {S:.4g}",
                           f"S = \\frac{{\\sqrt{{3}}}}{4} \\times {a}^2 \\approx {S:.4g}")]
            result = {"perimeter": C, "area": round(S, 6)}
        elif shape == "trapezoid":
            a, b, h = params.get("a", 0), params.get("b", 0), params.get("h", 0)
            S = (a + b) * h / 2
            steps = [_step("Diện tích hình thang",
                           f"S = (a+b)/2 × h = ({a}+{b})/2 × {h} = {S}",
                           f"S = \\frac{{({a}+{b}) \\times {h}}}{{2}} = {S}")]
            result = {"area": S}
        else:
            return SolverResult(False, "Hình học", None, error=f"Hình {shape} chưa hỗ trợ")

        return SolverResult(True, f"Hình học: {shape}", result, "", steps)


# ═══════════════════════════════════════════════════════════════
# LỚP 7
# ═══════════════════════════════════════════════════════════════

class Grade7Solvers:
    """Lớp 7: Số hữu tỉ, Số thực, Đại số, Tỉ lệ, Tam giác, Xác suất"""

    # ── Căn bậc hai ──
    @staticmethod
    def square_root(n) -> SolverResult:
        expr = sqrt(sp.sympify(n))
        simplified = simplify(expr)
        steps = [
            _step("Tính căn bậc hai", f"√{n}", f"\\sqrt{{{n}}}"),
            _step("Rút gọn", str(simplified), _latex(simplified)),
        ]
        return SolverResult(True, "Căn bậc hai số học",
                            str(simplified), _latex(simplified), steps)

    # ── Giá trị tuyệt đối ──
    @staticmethod
    def absolute_value(expr_str: str) -> SolverResult:
        x = symbols('x')
        try:
            expr = sp.sympify(expr_str)
            result = Abs(expr)
            val = simplify(result)
            steps = [_step("|biểu thức|", f"|{expr_str}| = {val}", _latex(val))]
            return SolverResult(True, "Giá trị tuyệt đối",
                                str(val), _latex(val), steps)
        except Exception as e:
            return SolverResult(False, "Giá trị tuyệt đối", None, error=str(e))

    # ── Tỉ lệ thức ──
    @staticmethod
    def proportion(a, b, c, unknown_pos: int = 4) -> SolverResult:
        """
        Giải tỉ lệ thức a/b = c/x (unknown_pos=4) hoặc a/b = x/c (3), v.v.
        unknown_pos: vị trí của ẩn (1,2,3,4)
        """
        x = symbols('x')
        vals = [sp.sympify(v) for v in [a, b, c]]
        if unknown_pos == 4:
            eq = Eq(vals[0] / vals[1], vals[2] / x)
        elif unknown_pos == 3:
            eq = Eq(vals[0] / vals[1], x / vals[2])
        elif unknown_pos == 2:
            eq = Eq(vals[0] / x, vals[1] / vals[2])
        else:
            eq = Eq(x / vals[0], vals[1] / vals[2])
        sol = solve(eq, x)
        result = sol[0] if sol else None
        steps = [
            _step("Tỉ lệ thức", str(eq), _latex(eq)),
            _step("Tích ngoại bằng tích nội (nhân chéo)",
                  f"→ x = {result}", _latex(result) if result else ""),
        ]
        return SolverResult(True, "Tỉ lệ thức",
                            str(result), _latex(result) if result else "", steps)

    # ── Đại lượng tỉ lệ thuận / nghịch ──
    @staticmethod
    def proportional(x_val, y_val, find_x2, kind: str = "direct") -> SolverResult:
        """
        kind = 'direct': y = kx  →  y2 = k * find_x2
        kind = 'inverse': y = k/x  →  y2 = k / find_x2
        """
        k = sp.Rational(y_val, x_val) if kind == "direct" else sp.sympify(x_val * y_val)
        y2 = k * sp.sympify(find_x2) if kind == "direct" else k / sp.sympify(find_x2)
        steps = [
            _step("Tìm hệ số k",
                  f"k = {k} ({'y/x' if kind == 'direct' else 'x·y'})", _latex(k)),
            _step("Tính y₂",
                  f"y₂ = k {'×' if kind == 'direct' else '/'} x₂ = {y2}", _latex(y2)),
        ]
        return SolverResult(True,
                            f"Đại lượng tỉ lệ {'thuận' if kind == 'direct' else 'nghịch'}",
                            str(y2), _latex(y2), steps)

    # ── Đa thức một biến ──
    @staticmethod
    def polynomial_ops(p_str: str, q_str: str, op: str = "+") -> SolverResult:
        x = symbols('x')
        try:
            P = sp.sympify(p_str.replace("^", "**"))
            Q = sp.sympify(q_str.replace("^", "**"))
            ops = {'+': P + Q, '-': P - Q, '*': expand(P * Q)}
            result = expand(ops.get(op, P + Q))
            steps = [
                _step("Biểu thức", f"({p_str}) {op} ({q_str})",
                      f"({_latex(P)}) {op} ({_latex(Q)})"),
                _step("Kết quả", str(result), _latex(result)),
            ]
            return SolverResult(True, "Đa thức một biến",
                                str(result), _latex(result), steps)
        except Exception as e:
            return SolverResult(False, "Đa thức một biến", None, error=str(e))

    # ── Tam giác: kiểm tra bất đẳng thức tam giác ──
    @staticmethod
    def triangle_check(a, b, c) -> SolverResult:
        a, b, c = float(a), float(b), float(c)
        valid = (a + b > c) and (b + c > a) and (a + c > b)
        if not valid:
            return SolverResult(True, "Bất đẳng thức tam giác",
                                False, "",
                                [_step("Kết luận",
                                       f"Ba cạnh {a}, {b}, {c} KHÔNG tạo thành tam giác", "")])
        # Phân loại
        sides = sorted([a, b, c])
        if abs(sides[0]**2 + sides[1]**2 - sides[2]**2) < 1e-9:
            kind = "vuông"
        elif sides[0]**2 + sides[1]**2 > sides[2]**2:
            kind = "nhọn"
        else:
            kind = "tù"
        if a == b == c:
            kind += " – đều"
        elif a == b or b == c or a == c:
            kind += " – cân"
        steps = [
            _step("Kiểm tra bất đẳng thức",
                  f"{a}+{b}>{c}: {a+b>c}\n{b}+{c}>{a}: {b+c>a}\n{a}+{c}>{b}: {a+c>b}", ""),
            _step("Phân loại tam giác", f"Tam giác {kind}", ""),
        ]
        return SolverResult(True, "Bất đẳng thức tam giác & phân loại",
                            {"valid": True, "kind": kind}, "", steps)

    # ── Xác suất thực nghiệm ──
    @staticmethod
    def experimental_probability(favorable: int, total: int) -> SolverResult:
        p = Rational(favorable, total)
        steps = [
            _step("Xác suất thực nghiệm",
                  f"P = số lần xảy ra / tổng số lần = {favorable}/{total}",
                  f"P = \\frac{{{favorable}}}{{{total}}} = {_latex(p)}"),
        ]
        return SolverResult(True, "Xác suất thực nghiệm",
                            str(p), _latex(p), steps)


# ═══════════════════════════════════════════════════════════════
# LỚP 8
# ═══════════════════════════════════════════════════════════════

class Grade8Solvers:
    """Lớp 8: Đa thức nhiều biến, Hằng đẳng thức, PT bậc nhất, Hàm số, Thalès"""

    # ── Hằng đẳng thức đáng nhớ ──
    IDENTITIES = {
        "(a+b)^2": lambda a, b: (a + b)**2,
        "(a-b)^2": lambda a, b: (a - b)**2,
        "a^2-b^2": lambda a, b: a**2 - b**2,
        "(a+b)^3": lambda a, b: (a + b)**3,
        "(a-b)^3": lambda a, b: (a - b)**3,
        "a^3+b^3": lambda a, b: a**3 + b**3,
        "a^3-b^3": lambda a, b: a**3 - b**3,
    }

    @staticmethod
    def expand_identity(identity_key: str, a_expr: str, b_expr: str) -> SolverResult:
        a_sym = sp.sympify(a_expr.replace("^", "**"))
        b_sym = sp.sympify(b_expr.replace("^", "**"))
        identities = Grade8Solvers.IDENTITIES
        if identity_key not in identities:
            return SolverResult(False, "Hằng đẳng thức", None,
                                error=f"Hằng đẳng thức '{identity_key}' không hỗ trợ")
        raw = identities[identity_key](a_sym, b_sym)
        result = expand(raw)
        factored = factor(result)
        steps = [
            _step("Hằng đẳng thức áp dụng", identity_key,
                  identity_key.replace("^", "^{").replace("2", "2}").replace("3", "3}")),
            _step("Thay a = " + a_expr + ", b = " + b_expr, str(raw), _latex(raw)),
            _step("Khai triển", str(result), _latex(result)),
            _step("Nhân tử hoá", str(factored), _latex(factored)),
        ]
        return SolverResult(True, "Hằng đẳng thức đáng nhớ",
                            str(result), _latex(result), steps)

    # ── Phân thức đại số ──
    @staticmethod
    def rational_expression(num_str: str, den_str: str, op: str = "simplify",
                             num2_str: str = "1", den2_str: str = "1") -> SolverResult:
        x = symbols('x')
        try:
            num = sp.sympify(num_str.replace("^", "**"))
            den = sp.sympify(den_str.replace("^", "**"))
            expr = num / den
            if op == "simplify":
                result = cancel(expr)
                steps = [_step("Rút gọn phân thức", str(expr), _latex(expr)),
                         _step("Kết quả", str(result), _latex(result))]
            elif op in ("+", "-", "*", "/"):
                num2 = sp.sympify(num2_str.replace("^", "**"))
                den2 = sp.sympify(den2_str.replace("^", "**"))
                expr2 = num2 / den2
                ops_map = {'+': expr + expr2, '-': expr - expr2,
                           '*': expr * expr2, '/': expr / expr2}
                raw = ops_map[op]
                result = cancel(raw)
                steps = [_step("Phép tính", f"({num_str}/{den_str}) {op} ({num2_str}/{den2_str})",
                               f"{_latex(expr)} {op} {_latex(expr2)}"),
                         _step("Kết quả", str(result), _latex(result))]
            else:
                return SolverResult(False, "Phân thức", None, error="Phép tính không hợp lệ")
            return SolverResult(True, "Phân thức đại số",
                                str(result), _latex(result), steps)
        except Exception as e:
            return SolverResult(False, "Phân thức đại số", None, error=str(e))

    # ── Phương trình bậc nhất một ẩn ──
    @staticmethod
    def linear_equation(lhs_str: str, rhs_str: str) -> SolverResult:
        x = symbols('x')
        try:
            lhs = sp.sympify(lhs_str.replace("^", "**"))
            rhs = sp.sympify(rhs_str.replace("^", "**"))
            eq = Eq(lhs, rhs)
            sol = solve(eq, x)
            steps = [
                _step("Phương trình", f"{lhs_str} = {rhs_str}", _latex(eq)),
                _step("Chuyển vế, thu gọn",
                      f"{lhs - rhs} = 0", _latex(Eq(lhs - rhs, 0))),
                _step("Nghiệm", f"x = {sol[0]}" if sol else "Vô nghiệm hoặc vô số nghiệm",
                      _latex(sol[0]) if sol else ""),
            ]
            return SolverResult(True, "Phương trình bậc nhất một ẩn",
                                [str(s) for s in sol], _latex(sol[0]) if sol else "", steps)
        except Exception as e:
            return SolverResult(False, "Phương trình bậc nhất", None, error=str(e))

    # ── Hàm số bậc nhất y = ax + b ──
    @staticmethod
    def linear_function(a, b, x_val=None) -> SolverResult:
        x = symbols('x')
        a_s, b_s = sp.sympify(a), sp.sympify(b)
        f = a_s * x + b_s
        steps = [
            _step("Hàm số", f"y = {a}x + {b}", f"y = {_latex(f)}"),
            _step("Hệ số góc", f"a = {a} {'> 0: đồng biến' if float(a) > 0 else '< 0: nghịch biến'}",
                  f"a = {a}"),
            _step("Tung độ gốc", f"b = {b} (cắt trục Oy tại điểm (0, {b}))",
                  f"b = {b}"),
            _step("Giao trục Ox (nghiệm)",
                  f"x = {-b_s/a_s}" if a_s != 0 else "Song song trục Ox",
                  f"x_0 = {_latex(-b_s/a_s)}" if a_s != 0 else ""),
        ]
        result = {"function": str(f)}
        if x_val is not None:
            y_val = f.subs(x, sp.sympify(x_val))
            steps.append(_step(f"Tính y khi x = {x_val}",
                               f"y = {y_val}", _latex(y_val)))
            result["y_at_x"] = str(y_val)
        return SolverResult(True, "Hàm số bậc nhất", result, _latex(f), steps)

    # ── Định lí Pythagore ──
    @staticmethod
    def pythagorean(a=None, b=None, c=None) -> SolverResult:
        """Đúng 2 trong 3 cạnh được cho, tính cạnh còn lại. c = cạnh huyền"""
        if c is None:
            val = sqrt(sp.sympify(a)**2 + sp.sympify(b)**2)
            val = simplify(val)
            steps = [
                _step("Định lí Pythagore", f"c² = a² + b²",
                      "c^2 = a^2 + b^2"),
                _step("Tính cạnh huyền",
                      f"c = √({a}² + {b}²) = {val}",
                      f"c = \\sqrt{{{a}^2 + {b}^2}} = {_latex(val)}"),
            ]
            return SolverResult(True, "Định lí Pythagore",
                                str(val), _latex(val), steps)
        elif a is None:
            val = sqrt(sp.sympify(c)**2 - sp.sympify(b)**2)
            val = simplify(val)
            steps = [_step("Định lí Pythagore", f"a = √(c²-b²)",
                           f"a = \\sqrt{{{c}^2 - {b}^2}} = {_latex(val)}")]
            return SolverResult(True, "Định lí Pythagore",
                                str(val), _latex(val), steps)
        else:  # b is None
            val = sqrt(sp.sympify(c)**2 - sp.sympify(a)**2)
            val = simplify(val)
            steps = [_step("Định lí Pythagore", f"b = √(c²-a²)",
                           f"b = \\sqrt{{{c}^2 - {a}^2}} = {_latex(val)}")]
            return SolverResult(True, "Định lí Pythagore",
                                str(val), _latex(val), steps)

    # ── Hình học: diện tích tứ giác đặc biệt ──
    @staticmethod
    def quadrilateral_area(shape: str, **params) -> SolverResult:
        shape = shape.lower()
        if shape == "parallelogram":
            b, h = params.get("b", 0), params.get("h", 0)
            S = b * h
            steps = [_step("Diện tích hình bình hành",
                           f"S = đáy × chiều cao = {b} × {h} = {S}",
                           f"S = {b} \\times {h} = {S}")]
        elif shape == "rhombus":
            d1, d2 = params.get("d1", 0), params.get("d2", 0)
            S = d1 * d2 / 2
            steps = [_step("Diện tích hình thoi",
                           f"S = d₁×d₂/2 = {d1}×{d2}/2 = {S}",
                           f"S = \\frac{{{d1} \\times {d2}}}{{2}} = {S}")]
        elif shape == "rectangle":
            a, b = params.get("a", 0), params.get("b", 0)
            S = a * b
            steps = [_step("Diện tích hình chữ nhật",
                           f"S = {a} × {b} = {S}", f"S = {a} \\times {b} = {S}")]
        else:
            return SolverResult(False, "Hình học", None, error=f"{shape} chưa hỗ trợ")
        return SolverResult(True, f"Diện tích {shape}", {"area": S}, "", steps)


# ═══════════════════════════════════════════════════════════════
# LỚP 9
# ═══════════════════════════════════════════════════════════════

class Grade9Solvers:
    """Lớp 9: HPT, Bất PT, Căn thức, Lượng giác, Đường tròn, PT bậc hai, Viét"""

    # ── Hệ 2 phương trình bậc nhất 2 ẩn ──
    @staticmethod
    def system_linear_2(a1, b1, c1, a2, b2, c2) -> SolverResult:
        """
        a1*x + b1*y = c1
        a2*x + b2*y = c2
        """
        x, y = symbols('x y')
        try:
            sol = solve([Eq(a1*x + b1*y, c1), Eq(a2*x + b2*y, c2)], [x, y])
            steps = [
                _step("Hệ phương trình",
                      f"{a1}x + {b1}y = {c1}\n{a2}x + {b2}y = {c2}",
                      f"\\begin{{cases}} {a1}x + {b1}y = {c1} \\\\ {a2}x + {b2}y = {c2} \\end{{cases}}"),
                _step("Nghiệm", str(sol), ""),
            ]
            if sol:
                xv, yv = sol.get(x, sol.get(0)), sol.get(y, sol.get(1))
                return SolverResult(True, "Hệ phương trình bậc nhất hai ẩn",
                                    {"x": str(xv), "y": str(yv)},
                                    f"x={_latex(xv)},\\; y={_latex(yv)}", steps)
            else:
                steps.append(_step("Kết luận", "Hệ vô nghiệm hoặc vô số nghiệm", ""))
                return SolverResult(True, "Hệ phương trình bậc nhất hai ẩn",
                                    None, "", steps)
        except Exception as e:
            return SolverResult(False, "Hệ phương trình", None, error=str(e))

    # ── Bất phương trình bậc nhất một ẩn ──
    @staticmethod
    def linear_inequality(lhs_str: str, op: str, rhs_str: str) -> SolverResult:
        """op: '<', '<=', '>', '>='"""
        x = symbols('x', real=True)
        try:
            lhs = sp.sympify(lhs_str.replace("^", "**"))
            rhs = sp.sympify(rhs_str.replace("^", "**"))
            diff_expr = lhs - rhs
            op_map = {
                "<":  diff_expr < 0,
                "<=": diff_expr <= 0,
                ">":  diff_expr > 0,
                ">=": diff_expr >= 0,
            }
            ineq = op_map.get(op)
            sol = sp.solve(ineq, x)
            sol_str = str(sol)
            steps = [
                _step("Bất phương trình", f"{lhs_str} {op} {rhs_str}",
                      f"{_latex(lhs)} {op} {_latex(rhs)}"),
                _step("Chuyển vế", f"{_latex(diff_expr)} {op} 0", ""),
                _step("Nghiệm", sol_str, _latex(sol) if hasattr(sol, '__sympy__') else sol_str),
            ]
            return SolverResult(True, "Bất phương trình bậc nhất một ẩn",
                                sol_str, sol_str, steps)
        except Exception as e:
            return SolverResult(False, "Bất phương trình", None, error=str(e))

    # ── Căn thức bậc hai ──
    @staticmethod
    def radical_simplify(expr_str: str) -> SolverResult:
        try:
            expr = sp.sympify(expr_str.replace("^", "**").replace("√", "sqrt"))
            simplified = simplify(expr)
            steps = [
                _step("Biểu thức căn thức", expr_str, _latex(expr)),
                _step("Rút gọn", str(simplified), _latex(simplified)),
            ]
            return SolverResult(True, "Căn thức bậc hai",
                                str(simplified), _latex(simplified), steps)
        except Exception as e:
            return SolverResult(False, "Căn thức bậc hai", None, error=str(e))

    # ── Tỉ số lượng giác góc nhọn ──
    @staticmethod
    def trig_ratio(angle_deg: float, ratio: str) -> SolverResult:
        """ratio: 'sin', 'cos', 'tan', 'cot'"""
        angle_rad = math.radians(angle_deg)
        funcs = {
            "sin": math.sin, "cos": math.cos,
            "tan": math.tan, "cot": lambda a: 1 / math.tan(a)
        }
        if ratio not in funcs:
            return SolverResult(False, "Lượng giác", None,
                                error="ratio phải là sin/cos/tan/cot")
        val = funcs[ratio](angle_rad)
        # SymPy exact
        angle_sym = sp.Rational(int(angle_deg), 1)
        sym_funcs = {"sin": sin, "cos": cos, "tan": tan,
                     "cot": lambda a: cos(a) / sin(a)}
        exact = sym_funcs[ratio](angle_sym * pi / 180)
        exact_s = simplify(exact)
        steps = [
            _step(f"{ratio}({angle_deg}°)",
                  f"= {val:.6f} ≈ {val:.4g}",
                  f"{ratio}({angle_deg}^\\circ) = {_latex(exact_s)} \\approx {val:.4g}"),
        ]
        return SolverResult(True, "Tỉ số lượng giác",
                            round(val, 8), _latex(exact_s), steps)

    # ── Phương trình bậc hai một ẩn ──
    @staticmethod
    def quadratic_equation(a, b, c) -> SolverResult:
        x = symbols('x')
        a_s, b_s, c_s = sp.sympify(a), sp.sympify(b), sp.sympify(c)
        delta = b_s**2 - 4 * a_s * c_s
        steps = [
            _step("Phương trình", f"{a}x² + {b}x + {c} = 0",
                  f"{_latex(a_s)}x^2 + {_latex(b_s)}x + {_latex(c_s)} = 0"),
            _step("Tính delta Δ",
                  f"Δ = b² - 4ac = {b}² - 4×{a}×{c} = {delta}",
                  f"\\Delta = {_latex(delta)}"),
        ]
        if delta < 0:
            steps.append(_step("Kết luận", "Δ < 0 → Phương trình vô nghiệm thực", ""))
            return SolverResult(True, "Phương trình bậc hai",
                                [], "", steps)
        elif delta == 0:
            x0 = -b_s / (2 * a_s)
            steps.append(_step("Nghiệm kép",
                               f"Δ = 0 → x₁ = x₂ = -b/2a = {x0}",
                               f"x_1 = x_2 = {_latex(x0)}"))
            return SolverResult(True, "Phương trình bậc hai",
                                [str(x0)], _latex(x0), steps)
        else:
            x1 = (-b_s + sqrt(delta)) / (2 * a_s)
            x2 = (-b_s - sqrt(delta)) / (2 * a_s)
            x1, x2 = simplify(x1), simplify(x2)
            steps.append(_step("Hai nghiệm phân biệt",
                               f"x₁ = {x1}\nx₂ = {x2}",
                               f"x_1 = {_latex(x1)},\\quad x_2 = {_latex(x2)}"))
            return SolverResult(True, "Phương trình bậc hai",
                                [str(x1), str(x2)],
                                f"x_1={_latex(x1)},\\; x_2={_latex(x2)}", steps)

    # ── Định lý Viét ──
    @staticmethod
    def viet_theorem(a, b, c) -> SolverResult:
        a_s, b_s, c_s = sp.sympify(a), sp.sympify(b), sp.sympify(c)
        S = -b_s / a_s   # x1 + x2
        P = c_s / a_s    # x1 * x2
        delta = b_s**2 - 4 * a_s * c_s
        steps = [
            _step("Hệ thức Viét",
                  f"x₁ + x₂ = -b/a = {S}\nx₁ × x₂ = c/a = {P}",
                  f"x_1 + x_2 = {_latex(S)},\\quad x_1 x_2 = {_latex(P)}"),
            _step("Điều kiện có nghiệm",
                  f"Δ = {delta} {'≥ 0' if delta >= 0 else '< 0'}",
                  f"\\Delta = {_latex(delta)}"),
        ]
        return SolverResult(True, "Định lý Viét",
                            {"sum": str(S), "product": str(P)},
                            f"S={_latex(S)},\\; P={_latex(P)}", steps)

    # ── Hàm số y = ax² và đồ thị ──
    @staticmethod
    def quadratic_function(a, x_val=None) -> SolverResult:
        x = symbols('x')
        a_s = sp.sympify(a)
        f = a_s * x**2
        vertex = (0, 0)
        opens = "lên" if float(a) > 0 else "xuống"
        steps = [
            _step("Hàm số", f"y = {a}x²", f"y = {_latex(a_s)}x^2"),
            _step("Đỉnh (vertex)", "Đỉnh tại O(0, 0)", ""),
            _step("Chiều mở", f"a = {a} {'> 0' if float(a)>0 else '< 0'} → Parabol mở {opens}", ""),
        ]
        result = {"function": str(f), "vertex": vertex, "opens": opens}
        if x_val is not None:
            y_val = f.subs(x, sp.sympify(x_val))
            steps.append(_step(f"y khi x={x_val}", f"y = {y_val}", _latex(y_val)))
            result["y_at_x"] = str(y_val)
        return SolverResult(True, "Hàm số y = ax²", result, _latex(f), steps)

    # ── Đường tròn: tiếp tuyến, dây cung ──
    @staticmethod
    def circle_properties(r, chord_distance=None) -> SolverResult:
        r_s = sp.sympify(r)
        circ = 2 * pi * r_s
        area = pi * r_s**2
        steps = [
            _step("Đường tròn bán kính r", f"r = {r}", f"r = {r}"),
            _step("Chu vi", f"C = 2πr = {_latex(circ)}",
                  f"C = 2\\pi \\times {r} = {_latex(circ)}"),
            _step("Diện tích", f"S = πr² = {_latex(area)}",
                  f"S = \\pi \\times {r}^2 = {_latex(area)}"),
        ]
        result = {"circumference": str(circ), "area": str(area)}
        if chord_distance is not None:
            d = sp.sympify(chord_distance)
            half_chord = sqrt(r_s**2 - d**2)
            chord_len = 2 * half_chord
            steps.append(_step("Độ dài dây cung (cách tâm d)",
                               f"dây = 2√(r²-d²) = {chord_len}",
                               f"\\text{{dây}} = 2\\sqrt{{{r}^2 - {chord_distance}^2}} = {_latex(chord_len)}"))
            result["chord_length"] = str(chord_len)
        return SolverResult(True, "Đường tròn", result, "", steps)

    # ── Hình trụ, Hình nón, Hình cầu ──
    @staticmethod
    def solid_geometry(shape: str, **params) -> SolverResult:
        shape = shape.lower()
        if shape == "cylinder":
            r, h = sp.sympify(params.get("r")), sp.sympify(params.get("h"))
            S_xq = 2 * pi * r * h
            S_tp = 2 * pi * r * (r + h)
            V = pi * r**2 * h
            steps = [_step("Hình trụ", f"r={r}, h={h}",
                           f"r={r},\\; h={h}"),
                     _step("Diện tích xung quanh", str(S_xq), _latex(S_xq)),
                     _step("Diện tích toàn phần", str(S_tp), _latex(S_tp)),
                     _step("Thể tích", str(V), _latex(V))]
            return SolverResult(True, "Hình trụ",
                                {"S_xq": str(S_xq), "S_tp": str(S_tp), "V": str(V)}, "", steps)
        elif shape == "cone":
            r, h = sp.sympify(params.get("r")), sp.sympify(params.get("h"))
            l = sqrt(r**2 + h**2)  # đường sinh
            S_xq = pi * r * l
            S_tp = pi * r * (r + l)
            V = pi * r**2 * h / 3
            steps = [_step("Hình nón", f"r={r}, h={h}, l=√(r²+h²)={_latex(simplify(l))}",
                           f"r={r},\\; h={h},\\; l={_latex(simplify(l))}"),
                     _step("Diện tích xung quanh", str(simplify(S_xq)), _latex(simplify(S_xq))),
                     _step("Thể tích", str(simplify(V)), _latex(simplify(V)))]
            return SolverResult(True, "Hình nón",
                                {"S_xq": str(simplify(S_xq)), "V": str(simplify(V))}, "", steps)
        elif shape == "sphere":
            r = sp.sympify(params.get("r"))
            S = 4 * pi * r**2
            V = sp.Rational(4, 3) * pi * r**3
            steps = [_step("Hình cầu", f"r={r}", f"r={r}"),
                     _step("Diện tích mặt cầu", str(S), _latex(S)),
                     _step("Thể tích", str(V), _latex(V))]
            return SolverResult(True, "Hình cầu",
                                {"surface": str(S), "volume": str(V)}, "", steps)
        return SolverResult(False, "Hình học không gian", None,
                            error=f"{shape} chưa hỗ trợ")


# ═══════════════════════════════════════════════════════════════
# ROUTER TỔNG HỢP
# ═══════════════════════════════════════════════════════════════

class MathEngine:
    """
    Entry point chính. Nhận topic + params, route đến đúng solver.
    Sử dụng trong neural_symbolic.py như một công cụ tính chính xác.
    """
    TOPIC_MAP = {
        # Grade 6
        "power": Grade6Solvers.power,
        "evaluate": Grade6Solvers.evaluate_expression,
        "divisibility": Grade6Solvers.divisibility,
        "is_prime": Grade6Solvers.is_prime,
        "gcd_lcm": Grade6Solvers.gcd_lcm,
        "fraction": Grade6Solvers.fraction_ops,
        "percentage": Grade6Solvers.percentage,
        "geometry_2d": Grade6Solvers.geometry_2d,
        "set_operations": Grade6Solvers.set_operations,
        # Grade 7
        "square_root": Grade7Solvers.square_root,
        "absolute_value": Grade7Solvers.absolute_value,
        "proportion": Grade7Solvers.proportion,
        "proportional": Grade7Solvers.proportional,
        "polynomial_ops": Grade7Solvers.polynomial_ops,
        "triangle_check": Grade7Solvers.triangle_check,
        "experimental_prob": Grade7Solvers.experimental_probability,
        # Grade 8
        "identity": Grade8Solvers.expand_identity,
        "rational_expr": Grade8Solvers.rational_expression,
        "linear_eq": Grade8Solvers.linear_equation,
        "linear_fn": Grade8Solvers.linear_function,
        "pythagorean": Grade8Solvers.pythagorean,
        "quadrilateral": Grade8Solvers.quadrilateral_area,
        # Grade 9
        "system_linear": Grade9Solvers.system_linear_2,
        "linear_ineq": Grade9Solvers.linear_inequality,
        "radical": Grade9Solvers.radical_simplify,
        "trig": Grade9Solvers.trig_ratio,
        "quadratic_eq": Grade9Solvers.quadratic_equation,
        "viet": Grade9Solvers.viet_theorem,
        "quadratic_fn": Grade9Solvers.quadratic_function,
        "circle": Grade9Solvers.circle_properties,
        "solid": Grade9Solvers.solid_geometry,
    }

    @classmethod
    def solve(cls, topic: str, **params) -> SolverResult:
        solver = cls.TOPIC_MAP.get(topic)
        if not solver:
            return SolverResult(False, topic, None,
                                error=f"Topic '{topic}' chưa được hỗ trợ. "
                                      f"Các topic hợp lệ: {list(cls.TOPIC_MAP.keys())}")
        try:
            return solver(**params)
        except TypeError as e:
            return SolverResult(False, topic, None, error=f"Tham số không hợp lệ: {e}")
        except Exception as e:
            return SolverResult(False, topic, None, error=f"Lỗi solver: {e}")

    @classmethod
    def list_topics(cls) -> List[str]:
        return list(cls.TOPIC_MAP.keys())