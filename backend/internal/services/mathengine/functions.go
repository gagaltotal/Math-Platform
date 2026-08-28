package mathengine

import (
	"fmt"
	"math"
)

var constants = map[string]float64{
	"pi": math.Pi,
	"e":  math.E,
}

// maxFactorialN membatasi argumen factorial() agar hasilnya tetap masuk
// akal (di atas ini float64 sudah +Inf, dan komputasinya memang O(n) --
// tetap dibatasi supaya tidak ada yang iseng kirim factorial(1e9)).
const maxFactorialN = 5000

type mathFunc func(args []float64) (float64, error)

var functions = map[string]mathFunc{
	"sin":  unary(math.Sin),
	"cos":  unary(math.Cos),
	"tan":  unary(math.Tan),
	"asin": unary(math.Asin),
	"acos": unary(math.Acos),
	"atan": unary(math.Atan),
	"sinh": unary(math.Sinh),
	"cosh": unary(math.Cosh),
	"tanh": unary(math.Tanh),
	"sqrt": func(args []float64) (float64, error) {
		v, err := requireOne(args)
		if err != nil {
			return 0, err
		}
		if v < 0 {
			return 0, fmt.Errorf("sqrt tidak didefinisikan untuk bilangan negatif dalam ranah bilangan real")
		}
		return math.Sqrt(v), nil
	},
	"cbrt":  unary(math.Cbrt),
	"abs":   unary(math.Abs),
	"floor": unary(math.Floor),
	"ceil":  unary(math.Ceil),
	"round": unary(math.Round),
	"exp":   unary(math.Exp),
	"ln": func(args []float64) (float64, error) {
		v, err := requireOne(args)
		if err != nil {
			return 0, err
		}
		if v <= 0 {
			return 0, fmt.Errorf("ln hanya didefinisikan untuk bilangan positif")
		}
		return math.Log(v), nil
	},
	"log2": func(args []float64) (float64, error) {
		v, err := requireOne(args)
		if err != nil {
			return 0, err
		}
		if v <= 0 {
			return 0, fmt.Errorf("log2 hanya didefinisikan untuk bilangan positif")
		}
		return math.Log2(v), nil
	},
	"log": func(args []float64) (float64, error) {
		// log(x) => log basis 10; log(base, x) => log basis kustom.
		if len(args) == 1 {
			if args[0] <= 0 {
				return 0, fmt.Errorf("log hanya didefinisikan untuk bilangan positif")
			}
			return math.Log10(args[0]), nil
		}
		if len(args) == 2 {
			base, x := args[0], args[1]
			if base <= 0 || base == 1 || x <= 0 {
				return 0, fmt.Errorf("argumen log(basis, x) tidak valid")
			}
			return math.Log(x) / math.Log(base), nil
		}
		return 0, fmt.Errorf("log menerima 1 atau 2 argumen")
	},
	"pow": func(args []float64) (float64, error) {
		if len(args) != 2 {
			return 0, fmt.Errorf("pow menerima 2 argumen: pow(basis, pangkat)")
		}
		return math.Pow(args[0], args[1]), nil
	},
	"factorial": func(args []float64) (float64, error) {
		v, err := requireOne(args)
		if err != nil {
			return 0, err
		}
		if v < 0 || v != math.Trunc(v) {
			return 0, fmt.Errorf("factorial hanya berlaku untuk bilangan bulat non-negatif")
		}
		if v > maxFactorialN {
			return 0, fmt.Errorf("angka terlalu besar untuk factorial (maksimal %d)", maxFactorialN)
		}
		result := 1.0
		for i := 2.0; i <= v; i++ {
			result *= i
		}
		return result, nil
	},
	"max": func(args []float64) (float64, error) {
		if len(args) < 1 {
			return 0, fmt.Errorf("max butuh minimal 1 argumen")
		}
		m := args[0]
		for _, a := range args[1:] {
			if a > m {
				m = a
			}
		}
		return m, nil
	},
	"min": func(args []float64) (float64, error) {
		if len(args) < 1 {
			return 0, fmt.Errorf("min butuh minimal 1 argumen")
		}
		m := args[0]
		for _, a := range args[1:] {
			if a < m {
				m = a
			}
		}
		return m, nil
	},
}

func unary(f func(float64) float64) mathFunc {
	return func(args []float64) (float64, error) {
		v, err := requireOne(args)
		if err != nil {
			return 0, err
		}
		return f(v), nil
	}
}

func requireOne(args []float64) (float64, error) {
	if len(args) != 1 {
		return 0, fmt.Errorf("fungsi ini membutuhkan tepat 1 argumen")
	}
	return args[0], nil
}
