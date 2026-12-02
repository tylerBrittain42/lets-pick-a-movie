# Plan: Move the HTTP layer out of `package main`

Inspiration: Mat Ryer, ["How I write HTTP services in Go after 13 years"](https://grafana.com/blog/how-i-write-http-services-in-go-after-13-years/) (Feb 2024),
updated with newer Go features (we're on Go 1.27).

Goal: `main` stays thin, and everything HTTP-related lives in its own package
under `internal/` (e.g. `internal/server` or `internal/web`).

The rule for every step: `go build ./... && go vet ./... && go test ./...`
should pass before moving on. Use compiler errors as a to-do list.

---

## Step 0: Clean starting point

- [x] Commit the current staged work so the refactor is its own diff.

## Step 1: Create the package with `NewServer` + `routes.go`

Article section: _"The `NewServer` constructor"_ and _"Map the entire API surface in `routes.go`"_.

- [ ] Pick a package name that says what it provides (avoid `handlers`, `utils`).
- [ ] `NewServer`: dependencies in, `http.Handler` out. It creates the mux,
      calls `addRoutes`, then wraps the mux in middleware.
- [ ] `routes.go` / `addRoutes`: every route in one file. It returns nothing.
      Anything that can fail belongs in `run`.
- [ ] Move handler files with `git mv` (keeps history) and update `package` lines.
- [ ] Decide where `handleHome`, `handleUploadCsv`, `handleOverlap`,
      `middlewareLogReq`, `statusRecorder`, `responseHelper.go` go.
- [ ] **Use Go 1.22+ mux patterns throughout** (`"POST /users/register"`, `{name}`, `{$}`).
      **Decision:** keep the nested `users`/`movies` muxes with `StripPrefix`,
      or flatten to one mux with full paths so the whole API is visible in one place?
- [ ] Test file: `server` or `server_test` package? Look at what it accesses.

Questions:

- What does `NewServer` take as arguments? List only what handlers actually use.
- Why `http.Handler` and not `*http.Server`? (Port and timeouts are deployment concerns, so they belong in `run`.)

## Step 2: Convert handlers to maker funcs

Article section: _"Maker funcs return the handler"_.

- [ ] Each handler becomes a function that takes its dependencies and returns `http.Handler`.
- [ ] Start with the dependency-free stubs (`handleHome`, `handleOverlap`) for practice.
- [ ] Then `handlePostRegisterUser`, `handleSingleMovie`, `handleAllMovies`: they take a
      `database.Querier` argument instead of reading `app.queries`.
- [ ] Remove the `application` struct once nothing uses it.
- [ ] Update `handle_user_test.go`: pass `fakeQuerier` as an argument instead of
      setting a struct field.

Remember: shared closure data is read-only. Writes need a mutex, and program state belongs in the DB.

## Step 3: `main` only calls `run`

Article section: _"`func main()` only calls `run()`"_.

- [ ] `run` takes OS-level inputs as arguments (`ctx`, `getenv`, stdout/stderr, args) and returns an `error`.
- [ ] `main`: build the context, call `run`, print the error and `os.Exit(1)` on failure.
- [ ] Inside `run`: load config through the injected `getenv`, open the DB, call `NewServer`,
      build the `http.Server` (port, timeouts).
- [ ] Replace `log.Fatal` calls. They exit the process and make `run` untestable.
- [ ] **Decision:** where does `godotenv.Load()` live once `getenv` is injected?
- [ ] Remove `fmt.Print(dbUrl)`. It prints connection details to stdout.

Article typo to ignore: the `main` snippet calls `run(ctx, os.Getenv, os.Stderr)`,
which doesn't match the `run` signature shown just above it.

## Step 4: Graceful shutdown

Article section: _"Gracefully shutting down"_.

- [ ] `signal.NotifyContext` inside `run` (not `main`).
- [ ] `ListenAndServe` in a goroutine; `http.Server.Shutdown` with a timeout when ctx is done.
- [ ] Question: why can't `ListenAndServe` stay on the main goroutine?

## Step 5: Modernize middleware (newer Go)

Article section: _"The adapter pattern for middleware"_. `middlewareLogReq` already has this shape.

- [ ] **`log/slog`** (Go 1.21+): replace `fmt.Printf` in the logging middleware with
      structured logging. Pass the logger in as a dependency, as the article does with its `*Logger`.
- [ ] **`http.CrossOriginProtection`** (Go 1.25+): we accept HTML form POSTs,
      so CSRF applies. Wrap the mux with it in `NewServer`. The article doesn't cover this
      because its examples are JSON APIs.
- [ ] Decide middleware order. Which wraps which, and why does it matter?

## Step 6: Testing

Article section: _"Designing for testability"_.

- [ ] Router-level test: send requests through `NewServer(...)` with `httptest`.
      This catches routing mistakes (wrong path, missing `{$}`, `StripPrefix`) that
      handler-level tests miss.
- [ ] **`t.Context()`** (Go 1.24+): use it instead of `context.WithCancel` + `t.Cleanup(cancel)`.
- [ ] (Optional) End-to-end test through `run` with an injected `getenv` pointing
      at a temp or in-memory SQLite DB.
- [ ] (Optional) `/healthz` endpoint + a `waitForReady` helper instead of sleeps.
- [ ] Keep `fakeQuerier` unit tests where they're useful. The article's preference for
      end-to-end tests is an opinion; try both.

## Step 7 (optional, later): Form validation

Article section: _"Validating data"_.

- [ ] Adapt the `Validator` idea (`Valid(ctx) map[string]string`) to the register form:
      parse form → struct → `Valid` → re-render the page with problems.
- [ ] Keep `Valid` to quick checks (required, format, length). Duplicate-username checks need the DB, so they go elsewhere.

---

## Skip from the article

- **JSON `encode`/`decode` helpers.** We use HTML forms + templ, not JSON. Keep the principle
  (parse requests in one place) but not the JSON-specific code.
- **`sync.Once` template setup.** templ compiles templates to Go, so nothing to defer.

## Opinion, not rule

- Long `NewServer` argument lists are fine at this size. A deps struct later is OK.
- Unit vs. end-to-end testing balance is up to us.

## Further reading

- Ben Johnson, "Standard Package Layout"
- go.dev blog: "Package names"
- `net/http` docs: `ServeMux` patterns, `CrossOriginProtection`, `Server.Shutdown`
- `log/slog` package docs
- `testing.T.Context` docs
