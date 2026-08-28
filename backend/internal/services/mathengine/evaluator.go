package mathengine

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const maxExpressionLength = 500

// Point adalah satu titik (x, y) hasil evaluasi fungsi, dipakai frontend
// untuk menggambar grafik.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// parse melakukan validasi panjang lalu lexing + parsing. Dipanggil oleh
// semua entry point publik agar aturan keamanan (panjang, kompleksitas)
// konsisten di semua mode (evaluate/derivative/integral/plot).
func parse(expression string) (Node, error) {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return nil, fmt.Errorf("ekspresi tidak boleh kosong")
	}
	if len(expression) > maxExpressionLength {
		return nil, fmt.Errorf("ekspresi terlalu panjang (maksimal %d karakter)", maxExpressionLength)
	}
	lexer := NewLexer(expression)
	tokens, err := lexer.Tokenize()
	if err != nil {
		return nil, err
	}
	parser := NewParser(tokens)
	return parser.Parse()
}

func eval(node Node, vars map[string]float64) (float64, error) {
	switch n := node.(type) {
	case NumberNode:
		return n.Value, nil
	case VariableNode:
		if v, ok := vars[n.Name]; ok {
			return v, nil
		}
		if c, ok := constants[n.Name]; ok {
			return c, nil
		}
		return 0, fmt.Errorf("variabel/konstanta tidak dikenal: '%s' (hanya 'x', 'pi', 'e' yang didukung)", n.Name)
	case UnaryNode:
		v, err := eval(n.Operand, vars)
		if err != nil {
			return 0, err
		}
		if n.Op == TokMinus {
			return -v, nil
		}
		return v, nil
	case BinaryNode:
		l, err := eval(n.Left, vars)
		if err != nil {
			return 0, err
		}
		r, err := eval(n.Right, vars)
		if err != nil {
			return 0, err
		}
		switch n.Op {
		case TokPlus:
			return l + r, nil
		case TokMinus:
			return l - r, nil
		case TokStar:
			return l * r, nil
		case TokSlash:
			if r == 0 {
				return 0, fmt.Errorf("pembagian dengan nol tidak didefinisikan")
			}
			return l / r, nil
		case TokPercent:
			if r == 0 {
				return 0, fmt.Errorf("modulo dengan nol tidak didefinisikan")
			}
			return math.Mod(l, r), nil
		case TokCaret:
			result := math.Pow(l, r)
			if math.IsNaN(result) {
				return 0, fmt.Errorf("hasil pangkat tidak terdefinisi untuk basis/pangkat ini")
			}
			return result, nil
		}
		return 0, fmt.Errorf("operator tidak dikenal")
	case CallNode:
		fn, ok := functions[strings.ToLower(n.Name)]
		if !ok {
			return 0, fmt.Errorf("fungsi tidak dikenal: '%s'", n.Name)
		}
		args := make([]float64, len(n.Args))
		for i, a := range n.Args {
			v, err := eval(a, vars)
			if err != nil {
				return 0, err
			}
			args[i] = v
		}
		return fn(args)
	default:
		return 0, fmt.Errorf("node AST tidak dikenal")
	}
}

// runWithTimeout adalah lapisan pertahanan tambahan: walau grammar kita
// tidak Turing-complete (tidak ada loop/rekursi buatan user, jadi secara
// teori tidak bisa infinite loop), kita tetap membungkus evaluasi dengan
// timeout singkat sebagai defense-in-depth terhadap bug tak terduga di masa depan.
func runWithTimeout(fn func() (interface{}, error)) (interface{}, error) {
	type result struct {
		val interface{}
		err error
	}
	ch := make(chan result, 1)
	go func() {
		v, err := fn()
		ch <- result{v, err}
	}()
	select {
	case r := <-ch:
		return r.val, r.err
	case <-time.After(2 * time.Second):
		return nil, fmt.Errorf("evaluasi memakan waktu terlalu lama")
	}
}

// Evaluate mengevaluasi ekspresi matematika murni (tanpa variabel bebas,
// kecuali x jika disuplai lewat vars).
func Evaluate(expression string, vars map[string]float64) (float64, error) {
	res, err := runWithTimeout(func() (interface{}, error) {
		ast, err := parse(expression)
		if err != nil {
			return nil, err
		}
		return eval(ast, vars)
	})
	if err != nil {
		return 0, err
	}
	return res.(float64), nil
}

// Derivative menghitung turunan numerik f'(x0) memakai metode central
// difference. Pendekatan numerik dipilih (bukan differensiasi simbolik)
// karena jauh lebih sederhana untuk diimplementasikan secara aman & benar
// dibanding membangun computer algebra system (CAS) penuh.
func Derivative(expression string, x0 float64) (float64, error) {
	ast, err := parse(expression)
	if err != nil {
		return 0, err
	}
	const h = 1e-5
	fPlus, err := eval(ast, map[string]float64{"x": x0 + h})
	if err != nil {
		return 0, err
	}
	fMinus, err := eval(ast, map[string]float64{"x": x0 - h})
	if err != nil {
		return 0, err
	}
	return (fPlus - fMinus) / (2 * h), nil
}

// Integral menghitung integral tentu ∫[a,b] f(x) dx secara numerik memakai
// aturan Simpson (Simpson's rule) dengan n subinterval genap.
func Integral(expression string, a, b float64, n int) (float64, error) {
	if n < 2 {
		n = 1000
	}
	if n%2 != 0 {
		n++
	}
	if n > 100000 {
		n = 100000 // batas atas agar komputasi tetap ringan
	}
	ast, err := parse(expression)
	if err != nil {
		return 0, err
	}
	h := (b - a) / float64(n)
	sum, err := eval(ast, map[string]float64{"x": a})
	if err != nil {
		return 0, fmt.Errorf("gagal evaluasi di titik awal: %w", err)
	}
	fb, err := eval(ast, map[string]float64{"x": b})
	if err != nil {
		return 0, fmt.Errorf("gagal evaluasi di titik akhir: %w", err)
	}
	sum += fb

	for i := 1; i < n; i++ {
		xi := a + float64(i)*h
		fi, err := eval(ast, map[string]float64{"x": xi})
		if err != nil {
			continue // titik singular dilewati, bukan menggagalkan seluruh integral
		}
		if i%2 == 0 {
			sum += 2 * fi
		} else {
			sum += 4 * fi
		}
	}
	return (h / 3) * sum, nil
}

// EvaluatePlot mengevaluasi f(x) pada sejumlah titik sampel dalam rentang
// [xMin, xMax] untuk digambar sebagai grafik. Titik dengan hasil NaN/Inf
// (misal domain tidak valid) dilewati, bukan membuat seluruh request gagal.
func EvaluatePlot(expression string, xMin, xMax float64, steps int) ([]Point, error) {
	if steps < 2 {
		steps = 100
	}
	if steps > 2000 {
		steps = 2000
	}
	if xMax <= xMin {
		return nil, fmt.Errorf("rentang x tidak valid")
	}
	ast, err := parse(expression)
	if err != nil {
		return nil, err
	}

	points := make([]Point, 0, steps)
	step := (xMax - xMin) / float64(steps-1)
	for i := 0; i < steps; i++ {
		x := xMin + float64(i)*step
		y, err := eval(ast, map[string]float64{"x": x})
		if err != nil || math.IsNaN(y) || math.IsInf(y, 0) {
			continue
		}
		points = append(points, Point{X: x, Y: y})
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("tidak ada titik valid pada rentang ini")
	}
	return points, nil
}
