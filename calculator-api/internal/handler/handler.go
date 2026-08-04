package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"calculator-api/internal/evaluator"
	"calculator-api/internal/formatter"
	"calculator-api/internal/parser"
	"calculator-api/internal/tokenizer"
)

// maxExpressionBytes caps the request body. A calculator expression has no
// business being larger than a few KB; 64KB is a generous ceiling that still
// rejects multi-megabyte payloads designed to exhaust memory.
const maxExpressionBytes = 1 << 16 // 64 KiB

// CalculateRequest is the JSON body for POST /api/calculate.
type CalculateRequest struct {
	Expression string `json:"expression"`
	AngleMode  string `json:"angleMode"`
}

// ErrorBody is the error payload returned on failure.
type ErrorBody struct {
	Type     string `json:"type"`               // "syntax" | "domain"
	Message  string `json:"message"`            // human-readable
	Position *int  `json:"position,omitempty"`  // char offset (syntax only)
}

// CalculateResponse is the uniform JSON response. On success OK is true and
// Result is set; on failure OK is false and Error is set.
type CalculateResponse struct {
	OK     bool      `json:"ok"`
	Result *string   `json:"result,omitempty"`
	Error  *ErrorBody `json:"error,omitempty"`
}

// Calculate handles POST /api/calculate.
func Calculate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Bound the request body before decoding to prevent memory exhaustion.
	r.Body = http.MaxBytesReader(w, r.Body, maxExpressionBytes)

	var req CalculateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "syntax", "invalid JSON body", nil)
		return
	}
	if req.Expression == "" {
		writeError(w, http.StatusBadRequest, "syntax", "expression is required", nil)
		return
	}

	// Normalize and validate the angle mode. Empty defaults to degrees so
	// clients that omit the field (including older ones) keep working.
	mode := evaluator.AngleMode(strings.ToLower(strings.TrimSpace(req.AngleMode)))
	if mode == "" {
		mode = evaluator.Degrees
	}
	if mode != evaluator.Degrees && mode != evaluator.Radians {
		writeError(w, http.StatusBadRequest, "syntax", "angleMode must be 'deg' or 'rad'", nil)
		return
	}

	node, err := parser.Parse(req.Expression)
	if err != nil {
		if se, ok := err.(*tokenizer.SyntaxError); ok {
			pos := se.Pos
			writeError(w, http.StatusBadRequest, "syntax", se.Message, &pos)
		} else {
			writeError(w, http.StatusBadRequest, "syntax", err.Error(), nil)
		}
		return
	}

	result, err := evaluator.Evaluate(node, mode)
	if err != nil {
		if _, ok := err.(*evaluator.DomainError); ok {
			writeError(w, http.StatusUnprocessableEntity, "domain", err.Error(), nil)
			return
		}
		writeError(w, http.StatusInternalServerError, "domain", err.Error(), nil)
		return
	}

	formatted := formatter.Format(result)
	_ = json.NewEncoder(w).Encode(CalculateResponse{OK: true, Result: &formatted})
}

func writeError(w http.ResponseWriter, status int, typ, msg string, pos *int) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(CalculateResponse{
		OK:    false,
		Error: &ErrorBody{Type: typ, Message: msg, Position: pos},
	})
}

// Recover is middleware that turns any panic in the wrapped handler into a
// 500 response, so a single bad request can never kill the server process.
// The parser's depth guard makes the known stack-exhaustion case a 400; this
// is defense-in-depth for any unexpected panic.
func Recover(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic in handler: %v", rec)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(CalculateResponse{
					OK:    false,
					Error: &ErrorBody{Type: "internal", Message: "internal server error"},
				})
			}
		}()
		next(w, r)
	}
}
