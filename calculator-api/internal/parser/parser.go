package parser

import (
	"fmt"

	"calculator-api/internal/tokenizer"
)

// maxDepth bounds expression nesting to prevent stack exhaustion from
// pathological input (e.g. hundreds of thousands of '('). A legitimate
// calculator expression has fewer than ~20 levels; 100 is ample headroom
// while staying far below any goroutine-stack risk.
const maxDepth = 100

// Parser is a recursive-descent parser implementing the grammar:
//
//	expression := term (('+' | '-') term)*
//	term       := factor (('*' | '/') factor)*
//	factor     := '-' factor | power       // unary minus, looser than ^
//	power      := postfix ('^' factor)?    // right-assoc; recurses for 2^-3
//	postfix    := primary ('%')?
//	primary    := NUMBER | '(' expression ')' | FUNC '(' expression ')'
//	             FUNC = sqrt | log | ln | sen | sin | cos | tg | tan
type Parser struct {
	toks  []tokenizer.Token
	pos   int
	depth int
}

// Parse tokenizes and parses src into an AST.
func Parse(src string) (Node, error) {
	toks, err := tokenizer.Tokenize(src)
	if err != nil {
		return nil, err
	}
	p := &Parser{toks: toks}
	node, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.peek().Type != tokenizer.TokEOF {
		t := p.peek()
		return nil, &tokenizer.SyntaxError{t.Pos, fmt.Sprintf("unexpected token %q", t.Text)}
	}
	return node, nil
}

// enterDepth bumps the nesting counter and rejects input that nests deeper
// than maxDepth, turning a would-be stack overflow into a syntax error.
func (p *Parser) enterDepth(pos int) error {
	p.depth++
	if p.depth > maxDepth {
		return &tokenizer.SyntaxError{pos, "expression nesting exceeds maximum depth"}
	}
	return nil
}

func (p *Parser) peek() tokenizer.Token { return p.toks[p.pos] }

func (p *Parser) advance() tokenizer.Token {
	t := p.toks[p.pos]
	p.pos++
	return t
}

func (p *Parser) parseExpression() (Node, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == tokenizer.TokPlus || p.peek().Type == tokenizer.TokMinus {
		op := p.advance().Text
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		left = &BinaryNode{Op: op, Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) parseTerm() (Node, error) {
	left, err := p.parseFactor()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == tokenizer.TokStar || p.peek().Type == tokenizer.TokSlash {
		op := p.advance().Text
		right, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		left = &BinaryNode{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseFactor handles unary minus (looser than ^) then delegates to power.
func (p *Parser) parseFactor() (Node, error) {
	if p.peek().Type == tokenizer.TokMinus {
		p.advance()
		operand, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		return &UnaryMinusNode{Operand: operand}, nil
	}
	return p.parsePower()
}

// parsePower is right-associative: the right side recurses through factor,
// which allows 2^-3 and 2^3^2 (= 2^(3^2)).
func (p *Parser) parsePower() (Node, error) {
	base, err := p.parsePostfix()
	if err != nil {
		return nil, err
	}
	if p.peek().Type == tokenizer.TokCaret {
		p.advance()
		exp, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		return &BinaryNode{Op: "^", Left: base, Right: exp}, nil
	}
	return base, nil
}

// parsePostfix attaches a % marker to a primary.
func (p *Parser) parsePostfix() (Node, error) {
	node, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	if p.peek().Type == tokenizer.TokPercent {
		p.advance()
		node = &PercentNode{Operand: node}
	}
	return node, nil
}

func (p *Parser) parsePrimary() (Node, error) {
	t := p.peek()
	switch t.Type {
	case tokenizer.TokNumber:
		p.advance()
		return &NumberNode{Value: t.Value}, nil

	case tokenizer.TokLParen:
		p.advance()
		if err := p.enterDepth(t.Pos); err != nil {
			return nil, err
		}
		inner, err := p.parseExpression()
		p.depth--
		if err != nil {
			return nil, err
		}
		if p.peek().Type != tokenizer.TokRParen {
			return nil, &tokenizer.SyntaxError{p.peek().Pos, "expected ')'"}
		}
		p.advance()
		return inner, nil

	case tokenizer.TokFunc:
		p.advance()
		if p.peek().Type != tokenizer.TokLParen {
			return nil, &tokenizer.SyntaxError{p.peek().Pos, fmt.Sprintf("expected '(' after %s", t.Text)}
		}
		p.advance()
		if err := p.enterDepth(t.Pos); err != nil {
			return nil, err
		}
		arg, err := p.parseExpression()
		p.depth--
		if err != nil {
			return nil, err
		}
		if p.peek().Type != tokenizer.TokRParen {
			return nil, &tokenizer.SyntaxError{p.peek().Pos, fmt.Sprintf("expected ')' after %s argument", t.Text)}
		}
		p.advance()
		return &FuncNode{Name: t.Text, Arg: arg}, nil

	default:
		return nil, &tokenizer.SyntaxError{t.Pos, fmt.Sprintf("unexpected token %q", t.Text)}
	}
}
