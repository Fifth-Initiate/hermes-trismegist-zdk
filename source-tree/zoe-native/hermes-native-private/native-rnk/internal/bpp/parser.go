package bpp

import "fmt"

type Parser struct {
	toks []Token
	pos  int
}

func Parse(src string) (*Program, error) {
	ts, err := Lex(src)
	if err != nil {
		return nil, err
	}
	return (&Parser{toks: ts}).program()
}
func (p *Parser) peek() Token {
	if p.pos >= len(p.toks) {
		return Token{Kind: TokEOF}
	}
	return p.toks[p.pos]
}
func (p *Parser) get() Token {
	t := p.peek()
	if t.Kind != TokEOF {
		p.pos++
	}
	return t
}
func (p *Parser) accept(s string) bool {
	if p.peek().Text == s {
		p.pos++
		return true
	}
	return false
}
func (p *Parser) expect(s string) error {
	if !p.accept(s) {
		return fmt.Errorf("expect %q at %d got %q", s, p.peek().Pos, p.peek().Text)
	}
	return nil
}

func (p *Parser) ident() (string, error) {
	t := p.get()
	if t.Kind != TokIdent {
		return "", fmt.Errorf("expect identifier at %d", t.Pos)
	}
	return t.Text, nil
}

func (p *Parser) program() (*Program, error) {
	pr := &Program{Globals: map[string]Global{}, Funcs: map[string]*Func{}}
	for p.peek().Kind != TokEOF {
		n, err := p.ident()
		if err != nil {
			return nil, err
		}
		if p.accept("(") {
			f, err := p.fn(n)
			if err != nil {
				return nil, err
			}
			pr.Funcs[n] = f
			continue
		}
		if p.accept("[") {
			g, err := p.vector(n)
			if err != nil {
				return nil, err
			}
			pr.Globals[n] = g
			continue
		}
		g, err := p.global(n)
		if err != nil {
			return nil, err
		}
		pr.Globals[n] = g
	}
	return pr, nil
}
func (p *Parser) fn(name string) (*Func, error) {
	var params []string
	if !p.accept(")") {
		for {
			n, err := p.ident()
			if err != nil {
				return nil, err
			}
			params = append(params, n)
			if p.accept(")") {
				break
			}
			if err := p.expect(","); err != nil {
				return nil, err
			}
		}
	}
	b, err := p.stmt()
	if err != nil {
		return nil, err
	}
	return &Func{Name: name, Params: params, Body: b}, nil
}
func (p *Parser) vector(name string) (Global, error) {
	if !p.accept("]") {
		if p.peek().Kind == TokNumber {
			p.get()
		}
		if err := p.expect("]"); err != nil {
			return Global{}, err
		}
	}
	vals, err := p.initvals()
	if err != nil {
		return Global{}, err
	}
	return Global{Name: name, Values: vals, IsVector: true}, nil
}
func (p *Parser) global(name string) (Global, error) {
	vals, err := p.initvals()
	if err != nil {
		return Global{}, err
	}
	return Global{Name: name, Values: vals}, nil
}
func (p *Parser) initvals() ([]int64, error) {
	var vals []int64
	if p.accept(";") {
		return nil, nil
	}
	for {
		t := p.get()
		if t.Text == "-" && t.Kind == TokSym {
			n := p.get()
			if n.Kind != TokNumber {
				return nil, fmt.Errorf("expect number after minus at %d", n.Pos)
			}
			t = n
			t.Num = -t.Num
		}
		switch t.Kind {
		case TokNumber, TokTokenWord:
			vals = append(vals, t.Num)
		default:
			return nil, fmt.Errorf("expect constant at %d", t.Pos)
		}
		if p.accept(";") {
			return vals, nil
		}
		if err := p.expect(","); err != nil {
			return nil, err
		}
	}
}

func (p *Parser) stmt() (Stmt, error) {
	if p.accept("{") {
		var b Block
		for !p.accept("}") {
			s, err := p.stmt()
			if err != nil {
				return nil, err
			}
			b = append(b, s)
		}
		return b, nil
	}
	if p.peek().Kind == TokIdent {
		switch p.peek().Text {
		case "return":
			p.get()
			x, err := p.expr()
			if err != nil {
				return nil, err
			}
			if err := p.expect(";"); err != nil {
				return nil, err
			}
			return Return{x}, nil
		case "while":
			p.get()
			if err := p.expect("("); err != nil {
				return nil, err
			}
			c, err := p.expr()
			if err != nil {
				return nil, err
			}
			if err := p.expect(")"); err != nil {
				return nil, err
			}
			b, err := p.stmt()
			if err != nil {
				return nil, err
			}
			return While{c, b}, nil
		case "if":
			p.get()
			if err := p.expect("("); err != nil {
				return nil, err
			}
			c, err := p.expr()
			if err != nil {
				return nil, err
			}
			if err := p.expect(")"); err != nil {
				return nil, err
			}
			th, err := p.stmt()
			if err != nil {
				return nil, err
			}
			var el Stmt = Block{}
			if p.peek().Kind == TokIdent && p.peek().Text == "else" {
				p.get()
				el, err = p.stmt()
				if err != nil {
					return nil, err
				}
			}
			return If{c, th, el}, nil
		case "auto":
			p.get()
			ns, err := p.namelist()
			if err != nil {
				return nil, err
			}
			return Auto{ns}, nil
		case "extrn":
			p.get()
			ns, err := p.namelist()
			if err != nil {
				return nil, err
			}
			return Extrn{ns}, nil
		}
	}
	if p.accept(";") {
		return Block{}, nil
	}
	x, err := p.expr()
	if err != nil {
		return nil, err
	}
	if err := p.expect(";"); err != nil {
		return nil, err
	}
	return ExprStmt{x}, nil
}
func (p *Parser) namelist() ([]string, error) {
	var ns []string
	for {
		n, err := p.ident()
		if err != nil {
			return nil, err
		}
		ns = append(ns, n)
		if p.accept(";") {
			return ns, nil
		}
		if err := p.expect(","); err != nil {
			return nil, err
		}
	}
}

func (p *Parser) expr() (Expr, error) { return p.assign() }
func (p *Parser) assign() (Expr, error) {
	l, err := p.cmp()
	if err != nil {
		return nil, err
	}
	if p.accept("=") {
		r, err := p.assign()
		if err != nil {
			return nil, err
		}
		return Assign{l, r}, nil
	}
	return l, nil
}
func (p *Parser) cmp() (Expr, error) {
	l, err := p.add()
	if err != nil {
		return nil, err
	}
	for {
		op := p.peek().Text
		if op == "==" || op == "!=" || op == "<" || op == ">" || op == "<=" || op == ">=" {
			p.get()
			r, err := p.add()
			if err != nil {
				return nil, err
			}
			l = Binary{op, l, r}
			continue
		}
		return l, nil
	}
}
func (p *Parser) add() (Expr, error) {
	l, err := p.mul()
	if err != nil {
		return nil, err
	}
	for {
		op := p.peek().Text
		if op == "+" || op == "-" {
			p.get()
			r, err := p.mul()
			if err != nil {
				return nil, err
			}
			l = Binary{op, l, r}
			continue
		}
		return l, nil
	}
}
func (p *Parser) mul() (Expr, error) {
	l, err := p.unary()
	if err != nil {
		return nil, err
	}
	for {
		op := p.peek().Text
		if op == "*" || op == "/" || op == "%" {
			p.get()
			r, err := p.unary()
			if err != nil {
				return nil, err
			}
			l = Binary{op, l, r}
			continue
		}
		return l, nil
	}
}
func (p *Parser) unary() (Expr, error) {
	op := p.peek().Text
	if op == "-" || op == "!" {
		p.get()
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		return Unary{op, x}, nil
	}
	return p.postfix()
}
func (p *Parser) postfix() (Expr, error) {
	x, err := p.primary()
	if err != nil {
		return nil, err
	}
	for {
		if p.accept("[") {
			i, err := p.expr()
			if err != nil {
				return nil, err
			}
			if err := p.expect("]"); err != nil {
				return nil, err
			}
			x = Index{x, i}
			continue
		}
		if p.accept("++") {
			x = Post{"++", x}
			continue
		}
		return x, nil
	}
}
func (p *Parser) primary() (Expr, error) {
	t := p.get()
	switch t.Kind {
	case TokNumber, TokTokenWord:
		return Num{t.Num}, nil
	case TokIdent:
		if p.accept("(") {
			var args []Expr
			if !p.accept(")") {
				for {
					a, err := p.expr()
					if err != nil {
						return nil, err
					}
					args = append(args, a)
					if p.accept(")") {
						break
					}
					if err := p.expect(","); err != nil {
						return nil, err
					}
				}
			}
			return Call{t.Text, args}, nil
		}
		return Name{t.Text}, nil
	case TokSym:
		if t.Text == "(" {
			x, err := p.expr()
			if err != nil {
				return nil, err
			}
			if err := p.expect(")"); err != nil {
				return nil, err
			}
			return x, nil
		}
	}
	return nil, fmt.Errorf("expect expression at %d got %q", t.Pos, t.Text)
}
