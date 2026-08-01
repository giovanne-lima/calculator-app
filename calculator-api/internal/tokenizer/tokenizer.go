package tokenizer

import (
	"fmt"
	"strconv"
	"unicode"
)

// TokenType identifies the kind of a lexed token.
type TokenType int

const (
	TokNumber TokenType = iota
	TokPlus
	TokMinus
	TokStar
	TokSlash
	TokCaret
	TokPercent
	TokLParen
	TokRParen
	TokFunc
	TokEOF
)

func (t TokenType) String() string {
	switch t {
	case TokNumber:
		return "number"
	case TokPlus:
		return "+"
	case TokMinus:
		return "-"
	case TokStar:
		return "*"
	case TokSlash:
		return "/"
	case TokCaret:
		return "^"
	case TokPercent:
		return "%"
	case TokLParen:
		return "("
	case TokRParen:
		return ")"
	case TokFunc:
		return "function"
	case TokEOF:
		return "end of input"
	default:
		return "unknown"
	}
}

// Token is a single lexed token, carrying its source position for errors.
type Token struct {
	Type  TokenType
	Value float64 // valid only for TokNumber
	Pos   int     // byte offset in source
	Text  string  // raw source text
}

// SyntaxError carries a source position for parser/tokenizer failures.
type SyntaxError struct {
	Pos     int
	Message string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("syntax error at position %d: %s", e.Pos, e.Message)
}

// Tokenize converts a source string into a token slice ending with TokEOF.
func Tokenize(src string) ([]Token, error) {
	var tokens []Token
	i := 0
	for i < len(src) {
		ch := src[i]

		// whitespace
		if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' {
			i++
			continue
		}

		pos := i
		switch {
		case isDigit(ch) || ch == '.':
			start := i
			for i < len(src) && (isDigit(src[i]) || src[i] == '.') {
				i++
			}
			text := src[start:i]
			val, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return nil, &SyntaxError{pos, fmt.Sprintf("invalid number %q", text)}
			}
			tokens = append(tokens, Token{TokNumber, val, pos, text})

		case ch == '+':
			tokens = append(tokens, Token{TokPlus, 0, pos, "+"})
			i++
		case ch == '-':
			tokens = append(tokens, Token{TokMinus, 0, pos, "-"})
			i++
		case ch == '*':
			tokens = append(tokens, Token{TokStar, 0, pos, "*"})
			i++
		case ch == '/':
			tokens = append(tokens, Token{TokSlash, 0, pos, "/"})
			i++
		case ch == '^':
			tokens = append(tokens, Token{TokCaret, 0, pos, "^"})
			i++
		case ch == '%':
			tokens = append(tokens, Token{TokPercent, 0, pos, "%"})
			i++
		case ch == '(':
			tokens = append(tokens, Token{TokLParen, 0, pos, "("})
			i++
		case ch == ')':
			tokens = append(tokens, Token{TokRParen, 0, pos, ")"})
			i++

		case isLetter(rune(ch)):
			start := i
			for i < len(src) && isLetter(rune(src[i])) {
				i++
			}
			text := src[start:i]
			if isFuncName(text) {
				tokens = append(tokens, Token{TokFunc, 0, pos, text})
			} else {
				return nil, &SyntaxError{pos, fmt.Sprintf("unknown identifier %q", text)}
			}

		default:
			return nil, &SyntaxError{pos, fmt.Sprintf("unexpected character %q", string(ch))}
		}
	}
	tokens = append(tokens, Token{TokEOF, 0, len(src), ""})
	return tokens, nil
}

func isDigit(ch byte) bool   { return ch >= '0' && ch <= '9' }
func isLetter(r rune) bool   { return unicode.IsLetter(r) }

// isFuncName reports whether name is a recognized function identifier.
// Both Portuguese (sen, tg) and English (sin, tan) forms are accepted.
func isFuncName(name string) bool {
	switch name {
	case "sqrt", "log", "ln", "sen", "sin", "cos", "tg", "tan":
		return true
	}
	return false
}
