package evaluator

import (
	"fmt"
	"math"

	"calculator-api/internal/parser"
)

// DomainError is raised for a well-formed expression that is mathematically
// invalid (e.g. division by zero, even root of a negative number).
type DomainError struct {
	Message string
}

func (e *DomainError) Error() string { return e.Message }

// Evaluate walks an AST and returns the numeric result.
func Evaluate(node parser.Node) (float64, error) {
	switch n := node.(type) {
	case *parser.NumberNode:
		return n.Value, nil

	case *parser.UnaryMinusNode:
		v, err := Evaluate(n.Operand)
		if err != nil {
			return 0, err
		}
		return -v, nil

	case *parser.PercentNode:
		// Standalone or as a child of * / ^: pure fraction (operand/100).
		// As the right child of +/-, evalBinary computes the relative form,
		// so this path is only reached for the non-relative contexts.
		v, err := Evaluate(n.Operand)
		if err != nil {
			return 0, err
		}
		return v / 100, nil

	case *parser.FuncNode:
		v, err := Evaluate(n.Arg)
		if err != nil {
			return 0, err
		}
		return evalFunc(n.Name, v)

	case *parser.BinaryNode:
		return evalBinary(n)

	default:
		return 0, &DomainError{"unknown node type"}
	}
}

func evalBinary(n *parser.BinaryNode) (float64, error) {
	// + and - treat a PercentNode right child as relative (% of the left
	// operand). All other operators treat % as a pure fraction.
	if n.Op == "+" || n.Op == "-" {
		left, err := Evaluate(n.Left)
		if err != nil {
			return 0, err
		}
		if pct, ok := n.Right.(*parser.PercentNode); ok {
			rv, err := Evaluate(pct.Operand)
			if err != nil {
				return 0, err
			}
			frac := rv / 100
			if n.Op == "+" {
				return left + left*frac, nil
			}
			return left - left*frac, nil
		}
		right, err := Evaluate(n.Right)
		if err != nil {
			return 0, err
		}
		if n.Op == "+" {
			return left + right, nil
		}
		return left - right, nil
	}

	left, err := Evaluate(n.Left)
	if err != nil {
		return 0, err
	}
	right, err := Evaluate(n.Right)
	if err != nil {
		return 0, err
	}

	switch n.Op {
	case "*":
		return left * right, nil
	case "/":
		if right == 0 {
			return 0, &DomainError{"division by zero"}
		}
		return left / right, nil
	case "^":
		return evalPower(left, right)
	default:
		return 0, &DomainError{fmt.Sprintf("unknown operator %q", n.Op)}
	}
}

// evalPower implements sign-aware exponentiation.
//
//   - 0^0 is undefined (domain error).
//   - 0 raised to a negative power is division by zero.
//   - For a negative base, the exponent is recovered as an exact fraction via
//     continued fractions. An odd denominator (in lowest terms) yields a real
//     root (sign = -1 if the numerator is odd). An even denominator, or an
//     irrational exponent, is a domain error.
func evalPower(base, exp float64) (float64, error) {
	if base == 0 && exp == 0 {
		return 0, &DomainError{"0^0 is undefined"}
	}
	if base == 0 && exp < 0 {
		return 0, &DomainError{"division by zero: 0 raised to a negative power"}
	}

	if base < 0 {
		num, den, ok := RecoverRational(exp)
		if !ok {
			return 0, &DomainError{"no real result: negative base with an irrational exponent"}
		}
		if den%2 == 0 {
			return 0, &DomainError{"no real result: even root of a negative number"}
		}
		absResult := math.Pow(math.Abs(base), exp)
		if num%2 != 0 {
			return -absResult, nil
		}
		return absResult, nil
	}

	result := math.Pow(base, exp)
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, &DomainError{"no real result"}
	}
	return result, nil
}

// evalFunc dispatches a named unary function. Angles are in radians.
func evalFunc(name string, v float64) (float64, error) {
	switch name {
	case "sqrt":
		if v < 0 {
			return 0, &DomainError{"square root of a negative number"}
		}
		return math.Sqrt(v), nil

	case "log":
		if v <= 0 {
			return 0, &DomainError{"logarithm of a non-positive number"}
		}
		return math.Log10(v), nil

	case "ln":
		if v <= 0 {
			return 0, &DomainError{"logarithm of a non-positive number"}
		}
		return math.Log(v), nil

	case "sen", "sin":
		return math.Sin(v * math.Pi / 180), nil

	case "cos":
		return math.Cos(v * math.Pi / 180), nil

	case "tg", "tan":
		result := math.Tan(v * math.Pi / 180)
		// tan(90°), tan(270°), etc. are mathematically undefined. Due to
		// float64 imprecision, 90*π/180 is not exactly π/2, so math.Tan
		// returns a huge finite number instead of +Inf. Treat any result
		// beyond 1e15 as undefined (legitimate tan values are well under 1e7).
		if math.Abs(result) > 1e15 || math.IsInf(result, 0) || math.IsNaN(result) {
			return 0, &DomainError{"tangent is undefined at this value"}
		}
		return result, nil

	default:
		return 0, &DomainError{fmt.Sprintf("unknown function %q", name)}
	}
}
