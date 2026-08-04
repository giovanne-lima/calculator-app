package evaluator

import (
	"fmt"
	"math"

	"calculator-api/internal/parser"
)

// AngleMode selects how trigonometric arguments are interpreted.
type AngleMode string

const (
	Degrees AngleMode = "deg"
	Radians AngleMode = "rad"
)

// DomainError is raised for a well-formed expression that is mathematically
// invalid (e.g. division by zero, even root of a negative number).
type DomainError struct {
	Message string
}

func (e *DomainError) Error() string { return e.Message }

// Evaluate walks an AST and returns the numeric result. The angle mode only
// affects the trigonometric functions (sin, cos, tan); everything else is
// mode-independent. It is threaded as a parameter rather than held in package
// state so the evaluator stays pure and stateless.
func Evaluate(node parser.Node, mode AngleMode) (float64, error) {
	switch n := node.(type) {
	case *parser.NumberNode:
		return n.Value, nil

	case *parser.UnaryMinusNode:
		v, err := Evaluate(n.Operand, mode)
		if err != nil {
			return 0, err
		}
		return -v, nil

	case *parser.PercentNode:
		// Standalone or as a child of * / ^: pure fraction (operand/100).
		// As the right child of +/-, evalBinary computes the relative form,
		// so this path is only reached for the non-relative contexts.
		v, err := Evaluate(n.Operand, mode)
		if err != nil {
			return 0, err
		}
		return v / 100, nil

	case *parser.FuncNode:
		v, err := Evaluate(n.Arg, mode)
		if err != nil {
			return 0, err
		}
		return evalFunc(n.Name, v, mode)

	case *parser.BinaryNode:
		return evalBinary(n, mode)

	default:
		return 0, &DomainError{"unknown node type"}
	}
}

func evalBinary(n *parser.BinaryNode, mode AngleMode) (float64, error) {
	// + and - treat a PercentNode right child as relative (% of the left
	// operand). All other operators treat % as a pure fraction.
	if n.Op == "+" || n.Op == "-" {
		left, err := Evaluate(n.Left, mode)
		if err != nil {
			return 0, err
		}
		if pct, ok := n.Right.(*parser.PercentNode); ok {
			rv, err := Evaluate(pct.Operand, mode)
			if err != nil {
				return 0, err
			}
			frac := rv / 100
			if n.Op == "+" {
				return left + left*frac, nil
			}
			return left - left*frac, nil
		}
		right, err := Evaluate(n.Right, mode)
		if err != nil {
			return 0, err
		}
		if n.Op == "+" {
			return left + right, nil
		}
		return left - right, nil
	}

	left, err := Evaluate(n.Left, mode)
	if err != nil {
		return 0, err
	}
	right, err := Evaluate(n.Right, mode)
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

// toRadians converts an angle to radians according to the active mode. In
// Degrees mode the input is treated as degrees; in Radians mode it is passed
// through unchanged.
func toRadians(v float64, mode AngleMode) float64 {
	if mode == Degrees {
		return v * math.Pi / 180
	}
	return v
}

// evalFunc dispatches a named unary function. The angle mode applies only to
// sin, cos, and tan.
func evalFunc(name string, v float64, mode AngleMode) (float64, error) {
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
		return math.Sin(toRadians(v, mode)), nil

	case "cos":
		return math.Cos(toRadians(v, mode)), nil

	case "tg", "tan":
		result := math.Tan(toRadians(v, mode))
		// tan is undefined at odd multiples of π/2 (90°, 270°, ...). Due to
		// float64 imprecision the input never lands exactly on π/2, so math.Tan
		// returns a huge finite number instead of +Inf. Treat any result
		// beyond 1e15 as undefined (legitimate tan values are well under 1e7).
		// This threshold is mode-agnostic.
		if math.Abs(result) > 1e15 || math.IsInf(result, 0) || math.IsNaN(result) {
			return 0, &DomainError{"tangent is undefined at this value"}
		}
		return result, nil

	default:
		return 0, &DomainError{fmt.Sprintf("unknown function %q", name)}
	}
}
