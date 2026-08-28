// Package mathengine adalah evaluator ekspresi matematika yang AMAN by
// design: hanya memahami tata bahasa aritmetika (angka, operator, fungsi
// matematika bawaan, satu variabel "x"). Tidak ada assignment, loop,
// definisi fungsi, apalagi akses filesystem/network/OS — sehingga secara
// struktural tidak mungkin menjadi vektor RCE walau inputnya 100% dari user
// dan tidak diautentikasi. Ini BUKAN interpreter Wolfram Language lengkap,
// melainkan subset aman yang cukup untuk latihan & eksplorasi.
package mathengine

import (
	"fmt"
	"strings"
	"unicode"
)

type TokenType int

const (
	TokNumber TokenType = iota
	TokIdent
	TokPlus
	TokMinus
	TokStar
	TokSlash
	TokPercent
	TokCaret
	TokLParen
	TokRParen
	TokComma
	TokEOF
)

type Token struct {
	Type  TokenType
	Value string
	Pos   int
}

type Lexer struct {
	input []rune
	pos   int
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: []rune(input), pos: 0}
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) advance() rune {
	r := l.peek()
	l.pos++
	return r
}

func (l *Lexer) skipWhitespace() {
	for unicode.IsSpace(l.peek()) {
		l.advance()
	}
}

// Tokenize mengubah seluruh input menjadi daftar token. Mengembalikan error
// jika menemukan karakter yang sama sekali tidak dikenal grammar (misal
// tanda baca aneh, karakter kontrol, dsb) — daripada mencoba "menebak"
// maksud user, yang bisa membuka celah interpretasi ambigu.
func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token
	for {
		l.skipWhitespace()
		start := l.pos
		r := l.peek()
		if r == 0 {
			tokens = append(tokens, Token{Type: TokEOF, Pos: start})
			break
		}

		switch {
		case unicode.IsDigit(r) || r == '.':
			numStr, err := l.readNumber()
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, Token{Type: TokNumber, Value: numStr, Pos: start})
		case unicode.IsLetter(r) || r == '_':
			ident := l.readIdent()
			tokens = append(tokens, Token{Type: TokIdent, Value: ident, Pos: start})
		case r == '+':
			l.advance()
			tokens = append(tokens, Token{Type: TokPlus, Value: "+", Pos: start})
		case r == '-':
			l.advance()
			tokens = append(tokens, Token{Type: TokMinus, Value: "-", Pos: start})
		case r == '*':
			l.advance()
			tokens = append(tokens, Token{Type: TokStar, Value: "*", Pos: start})
		case r == '/':
			l.advance()
			tokens = append(tokens, Token{Type: TokSlash, Value: "/", Pos: start})
		case r == '%':
			l.advance()
			tokens = append(tokens, Token{Type: TokPercent, Value: "%", Pos: start})
		case r == '^':
			l.advance()
			tokens = append(tokens, Token{Type: TokCaret, Value: "^", Pos: start})
		case r == '(':
			l.advance()
			tokens = append(tokens, Token{Type: TokLParen, Value: "(", Pos: start})
		case r == ')':
			l.advance()
			tokens = append(tokens, Token{Type: TokRParen, Value: ")", Pos: start})
		case r == ',':
			l.advance()
			tokens = append(tokens, Token{Type: TokComma, Value: ",", Pos: start})
		default:
			return nil, fmt.Errorf("karakter tidak dikenal '%c' pada posisi %d", r, start)
		}

		// Batas jumlah token — mencegah input yang secara sengaja dibuat
		// sangat panjang/berulang untuk membebani parser.
		if len(tokens) > 400 {
			return nil, fmt.Errorf("ekspresi terlalu panjang/kompleks")
		}
	}
	return tokens, nil
}

func (l *Lexer) readNumber() (string, error) {
	var sb strings.Builder
	dotSeen := false
	for {
		r := l.peek()
		if unicode.IsDigit(r) {
			sb.WriteRune(l.advance())
		} else if r == '.' && !dotSeen {
			dotSeen = true
			sb.WriteRune(l.advance())
		} else if (r == 'e' || r == 'E') && sb.Len() > 0 {
			// notasi ilmiah, mis. 1e-5
			sb.WriteRune(l.advance())
			if l.peek() == '+' || l.peek() == '-' {
				sb.WriteRune(l.advance())
			}
		} else {
			break
		}
	}
	if sb.Len() == 0 || sb.String() == "." {
		return "", fmt.Errorf("angka tidak valid")
	}
	return sb.String(), nil
}

func (l *Lexer) readIdent() string {
	var sb strings.Builder
	for unicode.IsLetter(l.peek()) || unicode.IsDigit(l.peek()) || l.peek() == '_' {
		sb.WriteRune(l.advance())
	}
	return sb.String()
}
