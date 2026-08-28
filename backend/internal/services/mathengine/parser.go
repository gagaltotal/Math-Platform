package mathengine

import "fmt"

// Node adalah AST node. Semua tipe di bawah adalah "closed set" — tidak ada
// mekanisme ekstensi dinamis, sehingga permukaan serangan tetap tetap kecil
// dan bisa diaudit seluruhnya.
type Node interface{}

type NumberNode struct{ Value float64 }
type VariableNode struct{ Name string } // hanya "x" yang didukung
type BinaryNode struct {
	Op    TokenType
	Left  Node
	Right Node
}
type UnaryNode struct {
	Op      TokenType
	Operand Node
}
type CallNode struct {
	Name string
	Args []Node
}

const maxParseDepth = 60

type Parser struct {
	tokens []Token
	pos    int
	depth  int
}

func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens}
}

func (p *Parser) current() Token {
	if p.pos >= len(p.tokens) {
		return Token{Type: TokEOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() Token {
	t := p.current()
	p.pos++
	return t
}

func (p *Parser) expect(tt TokenType, symbol string) (Token, error) {
	if p.current().Type != tt {
		return Token{}, fmt.Errorf("diharapkan '%s' tapi menemukan '%s'", symbol, p.current().Value)
	}
	return p.advance(), nil
}

// Parse mem-parsing seluruh token menjadi satu AST. Mengembalikan error jika
// ada sisa token yang tidak terpakai (input tidak valid secara keseluruhan).
func (p *Parser) Parse() (Node, error) {
	node, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.current().Type != TokEOF {
		return nil, fmt.Errorf("token tidak terduga: '%s'", p.current().Value)
	}
	return node, nil
}

func (p *Parser) enterDepth() error {
	p.depth++
	if p.depth > maxParseDepth {
		return fmt.Errorf("ekspresi terlalu dalam/kompleks (terlalu banyak tanda kurung bersarang)")
	}
	return nil
}

func (p *Parser) exitDepth() { p.depth-- }

// expr := term (('+' | '-') term)*
func (p *Parser) parseExpr() (Node, error) {
	if err := p.enterDepth(); err != nil {
		return nil, err
	}
	defer p.exitDepth()

	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for p.current().Type == TokPlus || p.current().Type == TokMinus {
		op := p.advance().Type
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		left = BinaryNode{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// term := power (('*' | '/' | '%') power)*
func (p *Parser) parseTerm() (Node, error) {
	if err := p.enterDepth(); err != nil {
		return nil, err
	}
	defer p.exitDepth()

	left, err := p.parsePower()
	if err != nil {
		return nil, err
	}
	for p.current().Type == TokStar || p.current().Type == TokSlash || p.current().Type == TokPercent {
		op := p.advance().Type
		right, err := p.parsePower()
		if err != nil {
			return nil, err
		}
		left = BinaryNode{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// power := unary ('^' power)?   -- pangkat asosiatif kanan: 2^3^2 = 2^(3^2)
func (p *Parser) parsePower() (Node, error) {
	if err := p.enterDepth(); err != nil {
		return nil, err
	}
	defer p.exitDepth()

	base, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	if p.current().Type == TokCaret {
		p.advance()
		exponent, err := p.parsePower()
		if err != nil {
			return nil, err
		}
		return BinaryNode{Op: TokCaret, Left: base, Right: exponent}, nil
	}
	return base, nil
}

// unary := ('-' | '+')? primary
func (p *Parser) parseUnary() (Node, error) {
	if p.current().Type == TokMinus || p.current().Type == TokPlus {
		op := p.advance().Type
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return UnaryNode{Op: op, Operand: operand}, nil
	}
	return p.parsePrimary()
}

// primary := NUMBER | IDENT | IDENT '(' args ')' | '(' expr ')'
func (p *Parser) parsePrimary() (Node, error) {
	if err := p.enterDepth(); err != nil {
		return nil, err
	}
	defer p.exitDepth()

	tok := p.current()
	switch tok.Type {
	case TokNumber:
		p.advance()
		return parseNumberLiteral(tok.Value)
	case TokIdent:
		p.advance()
		name := tok.Value
		if p.current().Type == TokLParen {
			p.advance()
			var args []Node
			if p.current().Type != TokRParen {
				for {
					arg, err := p.parseExpr()
					if err != nil {
						return nil, err
					}
					args = append(args, arg)
					if p.current().Type == TokComma {
						p.advance()
						continue
					}
					break
				}
			}
			if _, err := p.expect(TokRParen, ")"); err != nil {
				return nil, err
			}
			if len(args) > 4 {
				return nil, fmt.Errorf("terlalu banyak argumen pada fungsi '%s'", name)
			}
			return CallNode{Name: name, Args: args}, nil
		}
		return VariableNode{Name: name}, nil
	case TokLParen:
		p.advance()
		inner, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(TokRParen, ")"); err != nil {
			return nil, err
		}
		return inner, nil
	default:
		return nil, fmt.Errorf("ekspresi tidak valid dekat '%s'", tok.Value)
	}
}

func parseNumberLiteral(s string) (Node, error) {
	var f float64
	if _, err := fmt.Sscanf(s, "%g", &f); err != nil {
		return nil, fmt.Errorf("angka tidak valid: %s", s)
	}
	return NumberNode{Value: f}, nil
}
