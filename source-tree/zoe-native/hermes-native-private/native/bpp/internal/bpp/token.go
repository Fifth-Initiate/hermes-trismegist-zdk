package bpp

import (
	"fmt"
	"sort"
	"strconv"
	"unicode"
)

type TokKind int

const (
	TokEOF TokKind = iota
	TokIdent
	TokNumber
	TokTokenWord
	TokString
	TokSym
)

type Token struct {
	Kind TokKind
	Text string
	Num  int64
	Pos  int
}

type Lexer struct {
	src []rune
	pos int
}

func Lex(s string) ([]Token, error) {
	for i, r := range s {
		if r == 0 {
			return nil, fmt.Errorf("unexpected NUL source character at byte %d", i)
		}
	}
	l := &Lexer{src: []rune(s)}
	var out []Token
	for {
		t, err := l.next()
		if err != nil {
			return nil, err
		}
		out = append(out, t)
		if t.Kind == TokEOF {
			return out, nil
		}
	}
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.src) {
		return 0
	}
	return l.src[l.pos]
}
func (l *Lexer) get() rune {
	c := l.peek()
	if c != 0 {
		l.pos++
	}
	return c
}
func (l *Lexer) unread() {
	if l.pos > 0 {
		l.pos--
	}
}

func (l *Lexer) ws() error {
	for {
		c := l.peek()
		if c == 0 {
			return nil
		}
		if unicode.IsSpace(c) {
			l.pos++
			continue
		}
		if c == '/' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '*' {
			l.pos += 2
			for {
				if l.pos+1 >= len(l.src) {
					return fmt.Errorf("unclosed comment")
				}
				if l.src[l.pos] == '*' && l.src[l.pos+1] == '/' {
					l.pos += 2
					break
				}
				l.pos++
			}
			continue
		}
		return nil
	}
}

func (l *Lexer) next() (Token, error) {
	if err := l.ws(); err != nil {
		return Token{}, err
	}
	start := l.pos
	c := l.get()
	if c == 0 {
		return Token{Kind: TokEOF, Pos: start}, nil
	}
	if unicode.IsLetter(c) || c == '_' {
		buf := []rune{c}
		for unicode.IsLetter(l.peek()) || unicode.IsDigit(l.peek()) || l.peek() == '_' {
			buf = append(buf, l.get())
		}
		return Token{Kind: TokIdent, Text: string(buf), Pos: start}, nil
	}
	if unicode.IsDigit(c) {
		buf := []rune{c}
		for unicode.IsDigit(l.peek()) {
			buf = append(buf, l.get())
		}
		base := 10
		if buf[0] == '0' && len(buf) > 1 {
			base = 8
		}
		n, err := strconv.ParseInt(string(buf), base, 64)
		if err != nil {
			return Token{}, fmt.Errorf("bad number at %d: %w", start, err)
		}
		return Token{Kind: TokNumber, Text: string(buf), Num: n, Pos: start}, nil
	}
	if c == '`' {
		var buf []rune
		for {
			d := l.get()
			if d == 0 {
				return Token{}, fmt.Errorf("unterminated token literal at %d", start)
			}
			if d == '`' {
				break
			}
			buf = append(buf, d)
		}
		text := string(buf)
		return Token{Kind: TokTokenWord, Text: text, Num: int64(TokenWord(text)), Pos: start}, nil
	}
	if c == '\'' {
		var v int64
		for {
			d := l.get()
			if d == 0 {
				return Token{}, fmt.Errorf("unterminated char literal")
			}
			if d == '\'' {
				break
			}
			if d == '*' {
				d = l.get()
				switch d {
				case 'n':
					d = '\n'
				case 't':
					d = '\t'
				case '0', 'e':
					d = 0
				}
			}
			v = (v << 8) | int64(byte(d))
		}
		return Token{Kind: TokNumber, Num: v, Text: "char", Pos: start}, nil
	}
	if c == '"' {
		var buf []rune
		for {
			d := l.get()
			if d == 0 {
				return Token{}, fmt.Errorf("unterminated string")
			}
			if d == '"' {
				break
			}
			if d == '*' {
				d = l.get()
				switch d {
				case 'n':
					d = '\n'
				case 't':
					d = '\t'
				case '0', 'e':
					d = 0
				}
			}
			buf = append(buf, d)
		}
		return Token{Kind: TokString, Text: string(buf), Pos: start}, nil
	}
	if (c == '=' || c == '!' || c == '<' || c == '>') && l.peek() == '=' {
		d := l.get()
		return Token{Kind: TokSym, Text: string([]rune{c, d}), Pos: start}, nil
	}
	if (c == '+' || c == '-') && l.peek() == c {
		d := l.get()
		return Token{Kind: TokSym, Text: string([]rune{c, d}), Pos: start}, nil
	}
	if (c == '&' && l.peek() == '&') || (c == '|' && l.peek() == '|') {
		d := l.get()
		return Token{Kind: TokSym, Text: string([]rune{c, d}), Pos: start}, nil
	}
	return Token{Kind: TokSym, Text: string(c), Pos: start}, nil
}

var tokenText = map[uint64]string{}
var tokenWordByText = map[string]uint64{}

func TokenWord(s string) uint64 {
	if w, ok := tokenWordByText[s]; ok {
		return w
	}
	var h uint64 = 1469598103934665603
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	h &= 0x7fffffffffffffff
	if h == 0 {
		h = 1
	}
	for {
		if prev, ok := tokenText[h]; !ok || prev == s {
			tokenText[h] = s
			tokenWordByText[s] = h
			return h
		}
		h++
		h &= 0x7fffffffffffffff
		if h == 0 {
			h = 1
		}
	}
}

func TokenLiteral(w int64) string {
	if s, ok := tokenText[uint64(w)]; ok {
		return s
	}
	return fmt.Sprintf("#%x", uint64(w))
}

func TokenVocabulary() []int64 {
	out := make([]int64, 0, len(tokenText))
	for w := range tokenText {
		out = append(out, int64(w))
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
