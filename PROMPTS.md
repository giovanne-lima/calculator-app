# Prompts Used

This project was built with AI assistance (Claude via the pi coding agent).
Per the case instructions ("Share any prompts that you used in your work"),
the key prompts are documented below, in order.

---

## 1. Design grill (specification phase)

**Prompt:**
> Grill me on every design decision for a full-stack calculator app before we
> build it. React + TypeScript frontend, Go backend, REST API. Operations:
> + − × ÷ ^ sqrt %. I want to be challenged on each decision — grammar,
> percent semantics, exponentiation edge cases, API contract, error handling,
> frontend behavior, testing strategy, deployment — until we've resolved every
> branch of the decision tree.

**Outcome:** A 21-question grill session that resolved every architectural
decision before any code was written. Decisions covered: single-expression
endpoint vs per-operation endpoints, discriminated error contract (syntax vs
domain), calculator `%` semantics (context-sensitive: relative for `+`/`-`,
fraction for `*`/`/`), `^` right-associativity, unary-minus precedence
(looser than `^`), sign-aware power via continued-fraction exponent recovery,
float64 core with display-time formatting, grammar structure, frontend
button-transform behavior, stdlib `net/http`, zero-CORS strategy (Vite proxy
+ Go embed), testing strategy, and flat-monorepo layout.

---

## 2. Build directive (implementation phase)

**Prompt:**
> Start building. Implement the full-stack calculator per the decisions from
> the grill session: Go recursive-descent parser + evaluator backend,
> React/TypeScript frontend with keyboard-editable input and button grid,
> unit tests for every layer, multi-stage Dockerfile, README.

**Outcome:** Backend implemented layer-by-layer (tokenizer → parser →
evaluator → formatter → HTTP handler) with per-layer unit tests. Frontend
implemented (transforms, API client, components) with unit tests. Dockerfile,
Makefile, and README written. All tests green; Docker build verified
end-to-end.

---

## 3. Security audit (review phase)

**Prompt:**
> Security wise, is the parser safe, can I inject a malicious command?

**Outcome:** Audited the tokenizer (strict allowlist — command injection
impossible), then load-tested DoS vectors. Found that ~500K nested parens
crashed the server via goroutine stack exhaustion (no recovery handler, no
body limit, no timeouts). Documented the four root causes.

---

## 4. DoS hardening (implementation phase)

**Prompt:**
> Yes, implement it. (referring to the four hardening fixes)

**Outcome:** Implemented four defense layers: parser depth guard (rejects
nesting >100 as a syntax error), `MaxBytesReader` body cap (64KB), panic
recovery middleware, and HTTP server timeouts. Verified the 500K-paren attack
now returns 400 in 16ms with the server staying alive. Added tests for each
layer.

## 5. Calculation history (implementation phase)

**Prompt:**
> Lets create a calculation history so people can see what they have
> calculated and also click and get back to that calculation

**Outcome:** Added a client-side history feature (localStorage, no backend
changes — keeps the backend's stateless architecture intact). New files:
`history.ts` (pure logic + storage), `History.tsx` (UI), `history.test.ts`
(10 tests). Only successful calculations are stored; entries are capped at 50,
most-recent-first. Clicking a history entry restores the expression into the
input with the cursor at the end. History survives page reloads and is
clearable via a Clear button. Found and fixed a vitest/jsdom quirk where
localStorage.setItem is undefined in the test environment (added a MemoryStorage
polyfill in test-setup.ts).

## 6. Scientific functions (implementation phase)

**Prompt:**
> Let's implement log, sin, cos, tan and ln

**Outcome:** Generalized the tokenizer's `TokSqrt` into a `TokFunc` token type
that carries the function name, replacing the hard-coded `SqrtNode` with a
generic `FuncNode{Name, Arg}` in the AST. The evaluator dispatches by name:
`sqrt`, `log` (base-10), `ln` (natural), `sin`/`sen`, `cos`, `tan`/`tg`.
English names are the primary button labels; Portuguese aliases (`sen`,
`tg`) are accepted for keyboard input. Angles are in **degrees** (calculator
convention — `sin(30)` = 0.5). Domain errors for log/ln (non-positive
input) and tangent (undefined values). Added tests for all functions and
their domain errors. Frontend button grid expanded from 6 to 7 rows with the
new functions.

---

**Prompt:**
> Let's add a DEG/RAD toggle for the trigonometric functions

**Outcome:** The evaluator's `Evaluate` function gained an `AngleMode`
parameter (`Degrees` / `Radians`) — threaded as a parameter, not package
state, so the evaluator stays pure and stateless. A `toRadians` helper
converts only in degrees mode; radians pass through unchanged. The tan domain
check (`> 1e15`) is mode-agnostic and unchanged. The HTTP request gained an
optional `angleMode` field (empty defaults to `"deg"` for backward
compatibility; case-insensitive; invalid values rejected with 400). The
frontend holds the mode in React state, toggled via a DEG/RAD badge in the
display corner (no grid restructure). History entries persist the mode per
calculation, so restoring a past entry reproduces its result (`sin(30)` = 0.5
in degrees, ~-0.988 in radians); legacy entries without a mode are treated as
degrees. Added backend tests (radian trig, case-insensitivity, invalid mode)
and frontend tests (mode in request body, history persistence, legacy load).

---

## How AI was used

- **Architecture & design:** The grill session produced the specification.
  AI challenged every decision; the human resolved each branch.
- **Implementation:** AI wrote the code under direction. The human reviewed
  every file, caught a logic bug in the auto-multiply rule (digit-after-digit
  was treated as multiplication — fixed to only auto-multiply after closed
  values), and directed the security audit and hardening.
- **No code was shipped unreviewed.** Every commit was read and verified
  against the design decisions before being committed.
