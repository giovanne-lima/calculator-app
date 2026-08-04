# Calculator

A full-stack calculator application: a React/TypeScript frontend and a Go
backend microservice. The frontend consumes a single REST endpoint that
parses and evaluates arithmetic expressions server-side.

## Architecture

```
calculator-web/   React + TypeScript (Vite)
calculator-api/   Go backend (stdlib net/http)
```

The backend owns a **recursive-descent parser** that builds an AST from an
expression string and a **tree-walking evaluator** that computes the result.
The frontend is a keyboard-editable input plus a button grid that inserts
tokens at the cursor.

## Setup

### Prerequisites
- Go 1.22+
- Node.js 20+

### Run in development (two terminals)

Terminal 1 — backend on `:8080`:
```bash
make dev-backend
# or: cd calculator-api && go run ./cmd/server
```

Terminal 2 — frontend on `:5173` (proxies `/api` → `:8080`, so no CORS):
```bash
make dev-frontend
# or: cd calculator-web && npm install && npm run dev
```
Open http://localhost:5173.

### Run with Docker (single binary, one port)

```bash
make docker
make run
# or: docker build -t calculator-app . && docker run --rm -p 8080:8080 calculator-app
```
Open http://localhost:8080. The Go binary embeds the built React bundle and
serves it together with the API on a single port.

## API

### `POST /api/calculate`

**Request**
```json
{ "expression": "2 + 3 * sqrt(16) - 10%", "angleMode": "deg" }
```

`angleMode` is optional and controls how trigonometric arguments are
interpreted: `"deg"` (degrees, the default) or `"rad"` (radians). It is
case-insensitive and whitespace-trimmed. An unrecognized value is rejected
as a syntax error (see below). Only `sin`, `cos`, and `tan` are affected;
everything else is mode-independent.

**Success** — `200`
```json
{ "ok": true, "result": "16.9" }
```

**Syntax error** (malformed expression) — `400`
```json
{ "ok": false, "error": { "type": "syntax", "message": "unexpected token \"+\"", "position": 4 } }
```

**Domain error** (mathematically invalid) — `422`
```json
{ "ok": false, "error": { "type": "domain", "message": "division by zero" } }
```

**Invalid angle mode** — `400`
```json
{ "ok": false, "error": { "type": "syntax", "message": "angleMode must be 'deg' or 'rad'" } }
```

`position` is a char offset into the expression, enabling the frontend to
indicate where a syntax error occurred.

### `GET /api/healthz`
Returns `200 ok`.

## Supported operations

`+  −  ×  ÷  ^  sqrt  %  log  ln  sin  cos  tan`

### Grammar (precedence, loosest → tightest)

```
expression := term (('+' | '-') term)*
term       := factor (('*' | '/') factor)*
factor     := '-' factor | power        // unary minus, looser than ^
power      := postfix ('^' factor)?    // right-assoc; allows 2^-3
postfix    := primary ('%')?
primary    := NUMBER | '(' expression ')' | FUNC '(' expression ')'
             FUNC = sqrt | log | ln | sin | cos | tan
             (sen/tg accepted as Portuguese aliases)
```

## Testing

```bash
make test        # backend + frontend unit tests
make cover       # generate coverage reports
```

- **Backend:** every layer is tested independently (tokenizer, parser,
  evaluator, continued-fraction recovery, formatter, HTTP handler) plus
  integration cases. Native `go test -coverprofile`.
- **Frontend:** the button-transform logic and API client are unit-tested
  with Vitest (`@vitest/coverage-v8`).

### Coverage

Generated coverage reports are build artifacts (gitignored); run `make cover`
and open `calculator-api/coverage.html` (backend) or
`calculator-web/coverage/index.html` (frontend).

**Backend** (Go, `go test -cover`):

| Package | Coverage |
|---|---|
| `internal/formatter` | 100% |
| `internal/parser` | 93.5% |
| `internal/handler` | 92.7% |
| `internal/evaluator` | 86.7% |
| `internal/tokenizer` | 75.8% |
| **Total** | **85.3%** |

**Frontend** (Vitest):

| File | Statements |
|---|---|
| `src/lib/api.ts` | 100% |
| `src/lib/transforms.ts` | 100% |

Pure-logic libraries (`api.ts`, `transforms.ts`) are fully covered. React
components are intentionally not unit-tested — they are thin rendering over
the tested transform/API logic, and DOM-rendering tests add maintenance cost
without meaningful signal.

## Design decisions

### Single expression endpoint (not per-operation endpoints)
`POST /api/calculate` takes a full expression and evaluates it server-side.
Parsing and evaluation is real server-side work that justifies the backend; a
set of per-operation endpoints (`/add`, `/sqrt`, …) would reduce the backend
to trivial `math` wrappers with nothing meaningful to test.

### Discriminated error contract
Errors carry a `type` of `syntax` or `domain` — a real domain distinction.
Syntax errors mean "fix your input"; domain errors mean "mathematically
invalid" (division by zero, even root of a negative). `position` lets the
frontend point at the offending character.

### Calculator `%` semantics (context-sensitive)
`%` is a postfix marker whose meaning depends on context:
- `200 + 5%` → **210** (relative: `200 + 200×0.05`)
- `200 - 5%` → **190** (relative)
- `200 + 5% + 3` → **213** (left-associative running value)
- `200 * 5%` → **10** (fraction: `200 × 0.05`)
- `200 / 5%` → **4000** (fraction)
- `5%` alone → **0.05** (fraction)
- `(200 + 5)%` → **2.05** (parens reset `%` to fraction)

The `+`/`-` evaluators detect a `PercentNode` right child and compute
relative; all other contexts use the pure fraction `operand/100`.

### Exponentiation
- `^` is **right-associative** (`2^3^2` = 512).
- Unary minus binds **looser** than `^` (`-2^2` = -4, standard math
  convention).
- `0^0` is a domain error (undefined).
- **Sign-aware power** for negative bases: the exponent is recovered as an
  exact fraction using continued fractions. An odd denominator (in lowest
  terms) yields a real root — e.g. `(-8)^(1/3)` = -2; `(-8)^(2/3)` = 4. An
  even denominator (`(-2)^0.5`) or an irrational exponent (`(-8)^sqrt(2)`)
  is a domain error. This is correct rather than a heuristic: rational
  exponents like 1/3 recover exactly within float64 precision, while
  irrationals are rejected at a bounded denominator.

### Scientific functions
- `sqrt(x)` — square root. Domain error if `x < 0`.
- `log(x)` — base-10 logarithm. Domain error if `x ≤ 0`.
- `ln(x)` — natural logarithm. Domain error if `x ≤ 0`.
- `sin(x)` / `sen(x)` — sine.
- `cos(x)` — cosine.
- `tan(x)` / `tg(x)` — tangent. Domain error when undefined
  (e.g. `tan(90)` in degrees, `tan(π/2)` in radians).

Trigonometric arguments follow the active **angle mode**, toggled in the UI
with a DEG/RAD badge in the display. The default is **degrees** (calculator
convention — `sin(30)` = 0.5); switch to radians for `sin(π/2)` = 1. The
mode travels with each request and is stored per history entry, so restoring
a past calculation reproduces its result. The `sen`/`tg` Portuguese aliases
are accepted regardless of mode.

### float64 with display-time formatting
The evaluator runs in float64. To strip noise like `0.1 + 0.2 =
0.30000000000000004`, the backend formats results to 12 significant figures
(integers in range are shown without decimals). Results are returned as
strings — a calculator's output is a display value. Arbitrary-precision
decimals were rejected because they give no correctness gain for irrational
results like `sqrt(2)`.

### stdlib `net/http` (no framework)
One endpoint does not justify a router framework. Go 1.22 method+pattern
routing handles the routes; the stdlib choice signals idiomatic Go.

### Zero CORS: Vite proxy in dev, embedded React in prod
In development, Vite proxies `/api` to the Go server — same origin, no CORS.
In production, the Go binary embeds the React bundle (`//go:embed`) and
serves it alongside the API on one port. CORS never exists in the codebase.

### Button transforms, raw keyboard
Buttons apply transforms (auto-insert `*` for implicit multiplication,
auto-close `sqrt()`, `)` no-op when unbalanced). Keyboard input passes
through raw; the backend's discriminated error contract catches anything
invalid. This keeps the parser the single source of truth and avoids fighting
the browser's native `<input>` cursor handling.

### Assumptions
- **Scope is a calculator, not a CAS.** Expressions are evaluated once on
  submit (no live preview), results are display strings, and the evaluator
  runs in float64. Correctness for irrational results (e.g. `sqrt(2)`) is
  display-precision, not symbolic exactness.
- **`%` is a calculator percentage**, not a modulo operator. Its
  context-sensitive semantics match physical calculators and finance use
  cases (discounts, markups), which is the realistic use case for this app.
- **No backend persistence.** Each request is stateless. Calculation history
  is stored client-side in the browser's localStorage (survives reloads, capped
  at 50 entries, clearable via the UI). The backend remains a single
  stateless endpoint.
- **Single-user, low-traffic.** The server is hardened against the obvious
  DoS vectors (deep nesting, oversized bodies, slow clients) but is not built
  for horizontal scale or auth.

## AI tooling

This project was built with AI assistance (Claude via the pi coding agent).
The prompts used and how AI was applied are documented in [PROMPTS.md](PROMPTS.md).
