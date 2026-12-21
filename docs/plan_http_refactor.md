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

- [x] Pick a package name that says what it provides (avoid `handlers`, `utils`). → `internal/server`
- [x] `NewServer`: dependencies in, `http.Handler` out. It creates the mux,
      calls `addRoutes`, then wraps the mux in middleware. → `server.New`
- [x] `routes.go` / `addRoutes`: every route in one file. It returns nothing.
      Anything that can fail belongs in `run`.
- [x] Move handler files with `git mv` (keeps history) and update `package` lines.
- [ ] Decide where `handleHome`, `handleUploadCsv`, `handleOverlap`,
      `middlewareLogReq`, `statusRecorder`, `responseHelper.go` go.
      → All moved except **`responseHelper.go`**, still in the repo root (`package main`, only a comment). Move or delete it.
- [x] **Use Go 1.22+ mux patterns throughout** (`"POST /users/register"`, `{name}`, `{$}`).
      **Decision:** keep the nested `users`/`movies` muxes with `StripPrefix`,
      or flatten to one mux with full paths so the whole API is visible in one place? → kept nested
- [x] Test file: `server` or `server_test` package? Look at what it accesses. → `server`

Questions:

- What does `NewServer` take as arguments? List only what handlers actually use.
- Why `http.Handler` and not `*http.Server`? (Port and timeouts are deployment concerns, so they belong in `run`.)

## Step 2: Convert handlers to maker funcs

Article section: _"Maker funcs return the handler"_.

- [x] Each handler becomes a function that takes its dependencies and returns `http.Handler`.
- [x] Start with the dependency-free stubs (`handleHome`, `handleOverlap`) for practice.
- [x] Then `handlePostRegisterUser`, `handleSingleMovie`, `handleAllMovies`: they take a
      `database.Querier` argument instead of reading `app.queries`.
- [x] Remove the `application` struct once nothing uses it.
- [x] Update `handle_user_test.go`: pass `fakeQuerier` as an argument instead of
      setting a struct field.

Remember: shared closure data is read-only. Writes need a mutex, and program state belongs in the DB.

## Step 3: `main` only calls `run`

Article section: _"`func main()` only calls `run()`"_.

- [x] `run` takes OS-level inputs as arguments (`ctx`, `getenv`, stdout/stderr, args) and returns an `error`.
      → `ctx` + `env` for now; `stderr` comes in Step 5.2; `args` not needed (no flags).
- [x] `main`: build the context, call `run`, print the error and `os.Exit(1)` on failure.
- [x] Inside `run`: load config through the injected `getenv`, open the DB, call `NewServer`,
      build the `http.Server` (port, timeouts). Also: empty `PORT`/`DATABASE_URL` checks, `db.PingContext`.
- [x] Replace `log.Fatal` calls. They exit the process and make `run` untestable.
- [x] **Decision:** where does `godotenv.Load()` live once `getenv` is injected? → `main`, before `run`
- [x] Remove `fmt.Print(dbUrl)`. It prints connection details to stdout.

Article typo to ignore: the `main` snippet calls `run(ctx, os.Getenv, os.Stderr)`,
which doesn't match the `run` signature shown just above it.

## Step 4: Graceful shutdown

Article section: _"Gracefully shutting down"_.

- [x] `signal.NotifyContext` inside `run` (not `main`). → SIGINT + SIGTERM
- [x] `ListenAndServe` in a goroutine; `http.Server.Shutdown` with a timeout when ctx is done.
      → error channel (buffer 1) + `select`; `ErrServerClosed` ignored; early `stop()` so a second Ctrl+C force-quits
- [x] Question: why can't `ListenAndServe` stay on the main goroutine?

## Step 5: Structured logging with `log/slog`

Article sections: _"The adapter pattern for middleware"_, _"Sometimes I return the middleware"_.
Goal: one logger, structured fields, levels, all output on **stderr**.
Also closes `plan_fix_later.md` #4 (internal errors sent to client) and #7 (logs to stderr).

- [x] **5.1 Read:** go.dev blog "Structured Logging with slog"; `log/slog` docs for `slog.New`,
      `NewTextHandler` vs `NewJSONHandler`, `Info`/`Error`, key-value fields.
      Prediction: what's the difference between a slog **Logger** and a **Handler**?
- [x] **5.2 Logger in `run`:** add a `stderr io.Writer` param to `run` (`main` passes `os.Stderr`).
      Create the logger with a text handler writing to it. Replace `run`'s `log.Printf` calls,
      putting variable parts in fields (`port`, `cause`), not in the message.
      Check: `go run . 2>/dev/null` hides the logs.
- [x] **5.3 Logger → middleware:** `server.New` takes the logger. `middlewareLogReq` gets it
      (extra arg, or a maker that returns the middleware). Log `method`, `path`, `status` as fields.
      → shape B: `newLogRequests(logger)` returns `func(http.Handler) http.Handler`.
- [x] **5.4 Logger → handlers:** thread `logger` through `addRoutes` into the makers that need it.
      Log 5xx errors with `logger.ErrorContext(r.Context(), ...)` (error as a field), send the client
      a generic message (#4). Decide a rule for 4xx (log or not, which level). One error key name.
      Never log passwords. Tests: pass a logger that writes to `io.Discard` (why not `nil`?).
      **Rule decided (2026-12-14):**
      - 4xx (client's fault) → `InfoContext`, or `WarnContext` when the pattern matters
        (e.g. username taken, which could be enumeration); client gets a **specific, helpful** message.
      - 5xx (our fault) → `ErrorContext` with the error field; client gets a **generic** message, never `err`.
      - Always `...Context(r.Context(), ...)`. Keys: **`"error"`**, **`"username"`**.
        Messages fixed + lowercase; variable data in fields. Never log passwords (raw or hashed).
      - Tests: `var fakeLogger = slog.New(slog.DiscardHandler)` in `handle_user_test.go`
        (a `nil` logger compiles but panics on the first log call).
  - [x] `handlePostRegisterUser`: `log.Printf` (parse form), lost errors on hash + GetUser 500s,
        raw DB error sent to client on CreateUser (#4); update 3 test call sites.
        → done (commit 94c4457). Optional polish: lowercase "Unable to parse form"; reword
        "unable to 'get user'"; one generic 500 text (`http.StatusText`); friendlier 4xx text than "bad"/"no user"/"no pw".
  - [x] `handleSingleMovie`: raw errors sent to client (unescape, GetMovie); `Render` error ignored.
        (#6, 404 vs 500, lives in the same `if`: optional here.)
        Question to answer: if templ's `Render` fails partway, can you still send a 500? What should you do with the error?
        → done (commit f0289de). Bad escape → 400, `sql.ErrNoRows` → 404 (#6), other DB error → 500.
        **Answer:** `Render` writes to `w` as it goes, and the first `Write` sends a 200. After that the
        status can't change (`http.Error` → "superfluous WriteHeader"), so **log only**:
        `context.Canceled` (client left) → Info, anything else → Error. Alternative: render into a
        `bytes.Buffer` first (can send a clean 500, costs memory + time-to-first-byte).
        Movie log key: **`"name"`** (the decoded path value; one variable since 5.5b).
        Open question: a client disconnect can show up as a write error (broken pipe) that doesn't wrap
        `context.Canceled`, so it logs at Error. Would `r.Context().Err() != nil` be a better check?
  - [x] `handleAllMovies`: raw error sent to client (GetMovies); `Render` error discarded with `_`.
        → done (commit f0289de), same pattern as `handleSingleMovie`. `movies[:10]` still there (#1).
  - [x] Tests: `handle_movie_test.go` (commit f0289de). `fakeQuerier` (in `handle_user_test.go`) now has
        `getMovie*` / `getMovies*` fields. One test is **skipped on purpose** (known bug; remove the
        `t.Skip` when fixed): `TestAllMoviesFewerThanTen` (#1).
- [x] **5.5 `main`:** its error output (before the logger exists) goes to **stderr** (#7).
      → done (2026-12-17). **Decision:** `main` creates the logger and passes `*slog.Logger` to `run`
      (instead of an `io.Writer`), so every line shares one format. **JSON by default** (Datadog etc.
      parse JSON automatically; text/`log` lines would be one raw string). `LOG_OUTPUT=text` switches to
      the text handler for local use. A `.env` load failure is logged as JSON (`LOG_OUTPUT` isn't known
      yet) and **exits 1**, so the Step 9.6 container problem is still open.
      Checked: `PORT= ... 2>/dev/null` → nothing; `>/dev/null` → error line; no `.env` → JSON line; exit 1.
      Local reading: `go run . |& jq -R 'fromjson? // .'`.
- [x] **5.5b Fix the double unescape (#8):** next after 5.5. Un-skip `TestSingleMovieThroughMuxPercentInTitle`.
      Read the `ServeMux` docs on how wildcard values are decoded. Tests that call `SetPathValue` with an
      escaped string will need updating too.
      → done (2026-12-20, commit 8963ef4). The handler uses `r.PathValue` as is; tests pass decoded values.
      The bad-escape 400 branch and its test row are gone: `net/http` answers `/movies/%zz` with a 400
      before the handler runs.

### Request IDs in logs (optional, after 5.5)

**Parked 2026-12-21** until the first automated deploy; picked up again in `plan_devops.md` D6.3.

Goal: every log line for one request carries the same `request_id`, so you can filter
the logs to one request. Practises `context.WithValue`, middleware shape B, and writing a
`slog.Handler`. Three pieces: **put** the ID in the context → **pass** `ctx` to log calls
(done in 5.4) → **read** it out in the handler.

- [ ] **5.6 Read:** `context.WithValue` docs + "context keys should be an unexported custom type";
      `slog.Handler` interface (`Enabled`, `Handle`, `WithAttrs`, `WithGroup`).
      Prediction: why must the key be a custom type and not a plain `string`?
- [ ] **5.7 Request ID middleware (put):** a maker (shape B) that, per request, generates an ID
      (look at `crypto/rand` + hex, or reuse an incoming `X-Request-ID` header) and stores it with
      `context.WithValue`, then calls `next` with `r.WithContext(...)`. Optional: echo it back in an
      `X-Request-ID` response header. Add a small exported/unexported getter to read it back.
- [ ] **5.8 Context-aware slog handler (read):** a type that **wraps** another `slog.Handler`;
      its `Handle(ctx, record)` adds `request_id` from `ctx` (if present) and delegates.
      `WithAttrs`/`WithGroup` must return a wrapped handler too (or the ID disappears on child loggers).
      Create it in `run` around the text/JSON handler.
- [ ] **5.9 Order + check:** request-ID middleware must be **outside** the logging middleware
      (so the request log line has the ID). Last wrap = outermost. Make sure the logging middleware
      uses a `...Context` call with `r.Context()`. Check: one request → every log line from it shares
      the same `request_id`; two requests → different IDs.
- Further: OpenTelemetry (`otelhttp`, trace/span IDs via an slog bridge) is the full version of this.

## Step 6: CSRF protection with `http.CrossOriginProtection`

Go 1.25+. We accept HTML form POSTs, so cross-site request forgery applies.
The article doesn't cover this because its examples are JSON APIs.

- [ ] **6.1 Read:** `net/http` docs for `CrossOriginProtection`. How does it decide a request is
      cross-origin (`Sec-Fetch-Site`, `Origin` vs `Host`)? Why does it need no tokens?
- [ ] **6.2 Wire it in `New`:** `http.NewCrossOriginProtection().Handler(h)`, one line per wrapper
      (the `var handler http.Handler` pattern).
- [ ] **6.3 Decide middleware order:** should a request blocked by CSRF still be logged?
      Last wrap = outermost = runs first.
- [ ] Check: `curl -X POST -H 'Sec-Fetch-Site: cross-site' localhost:8080/users/register` → 403;
      the same request without the header → normal handler response.

## Step 7: Testing

Article section: _"Designing for testability"_.

- [ ] Router-level test: send requests through `NewServer(...)` with `httptest`.
      This catches routing mistakes (wrong path, missing `{$}`, `StripPrefix`) that
      handler-level tests miss.
- [ ] **`t.Context()`** (Go 1.24+): use it instead of `context.WithCancel` + `t.Cleanup(cancel)`.
- [ ] (Optional) End-to-end test through `run` with an injected `getenv` pointing
      at a temp or in-memory SQLite DB.
- [ ] `/healthz` endpoint (**moved up**: `plan_devops.md` D2.2) + optional `waitForReady` helper instead of sleeps.
- [ ] Keep `fakeQuerier` unit tests where they're useful. The article's preference for
      end-to-end tests is an opinion; try both.

## Step 8 (optional, later): Form validation

Article section: _"Validating data"_.

- [ ] Adapt the `Validator` idea (`Valid(ctx) map[string]string`) to the register form:
      parse form → struct → `Valid` → re-render the page with problems.
- [ ] Keep `Valid` to quick checks (required, format, length). Duplicate-username checks need the DB, so they go elsewhere.

## Step 9: Containerize (Docker)

**Moved up:** this is now D2.3 of `plan_devops.md`. It no longer waits for Steps 6-8.

Not in the article. This is where Steps 3–5 pay off: config from env vars, graceful shutdown
on SIGTERM, logs on stderr. Best done after Step 5 (logging) and ideally Step 7 (`/healthz`).

- [ ] **9.1 Read:** Docker docs on **multi-stage builds** and **Dockerfile best practices**;
      look up **distroless** images (`gcr.io/distroless/static`) vs `alpine` vs `scratch`.
- [ ] **9.2 Build stage:** a `golang` image matching `go.mod` (1.27.1). Copy `go.mod`/`go.sum`
      first and download modules *before* copying the source. Why does that order speed up rebuilds?
- [ ] **9.3 Static binary:** the SQLite driver is `modernc.org/sqlite` (pure Go, no C), so
      `CGO_ENABLED=0` works and gives a fully static binary that can run in a minimal image.
      What would change if you used `mattn/go-sqlite3` (needs CGO)?
- [ ] **9.4 templ:** the generated `*_templ.go` files are committed, so the build needs no
      `templ generate`. Decide: keep committing them, or generate in the build stage
      (`templ` is a `tool` in `go.mod`, so `go tool templ generate`).
- [ ] **9.5 Runtime stage:** copy only the binary **and the `static/` directory**.
      `http.Dir("static")` and `"static/index.html"` are relative to the **working directory**,
      so set `WORKDIR` so that `static/` is found. Run as a **non-root** user.
- [ ] **9.6 Config:** no `.env` in the image. Pass `PORT`/`DATABASE_URL` as env vars
      (`docker run -e` / `--env-file`). ⚠️ `main` currently calls `log.Fatalf` if `.env` is missing,
      so the container would crash at startup (still true after 5.5: it now logs JSON + `os.Exit(1)`). Decide: tolerate a missing file (`errors.Is` +
      `os.ErrNotExist`), or skip `godotenv` when env vars are already set.
- [ ] **9.7 Database:** the SQLite file must **not** live inside the image (it'd be lost on every
      rebuild). Mount a **volume** and point `DATABASE_URL` at a path inside it.
- [ ] **9.8 `.dockerignore`:** at least `.env`, `database.db`, `.claude/`, `.git/`, the
      `lets-pick-a-movie` binary. Why does this matter for both image size *and* secrets?
- [ ] **9.9 Signals:** use the **exec form** of `CMD`/`ENTRYPOINT` (JSON array), not the shell form.
      Shell form runs your app under `/bin/sh`, which doesn't pass SIGTERM on, so graceful
      shutdown never runs. Also: `docker stop` waits **10s** before SIGKILL; your `Shutdown`
      timeout is also 10s. Make yours shorter, or raise `--stop-timeout`.
- [ ] **9.10 Logs:** `docker logs` shows stdout **and** stderr. Confirm your slog output appears.
- [ ] (Optional) `HEALTHCHECK` using `/healthz` from Step 7. Note distroless has no `curl`,
      so think about how the check would run.
- [ ] Check: `docker build`, `docker run -p 8080:8080 ...`, `curl` a few routes,
      `docker stop` → logs show `shutting down due to: terminated signal received`, then
      `docker ps -a` shows exit code **0**. Restart the container: is the data still there?

## Step 10: Paginate `/movies/`

Not in the article. Replaces the hardcoded `movies[:10]` in `handleAllMovies` (`plan_fix_later.md` #1)
and the `todo: paginate movies` comment. Independent of Steps 6–9, so it can be done any time after 5.4.
Touches every layer: SQL → sqlc → handler → templ.

- [ ] **10.1 Read:** "offset pagination vs keyset (cursor) pagination". SQLite docs for `LIMIT` / `OFFSET`.
      Prediction: why does `OFFSET` get slower on deep pages, and what can go wrong when rows are
      inserted between two page loads?
- [ ] **10.2 Decide the approach:** offset (`?page=3`) or keyset (`?after=<last name>`). Write down why.
      Offset is simpler; keyset scales better and doesn't skip/duplicate rows. Either is fine at this size.
- [ ] **10.3 Stable order first:** `GetMovies` currently has **no `ORDER BY`**. Why does pagination
      break without one? Pick a sort that's unique (or add a tiebreaker column).
- [ ] **10.4 SQL + sqlc:** a new query (or change `GetMovies`) that takes the page size and offset/cursor
      as parameters. Look at what Go types sqlc generates for the params. Watch the interaction of
      `LIMIT` with `GROUP BY` + `json_group_array`: are you limiting movies or joined rows?
      Re-run `sqlc generate`, and update `fakeQuerier` if the `Querier` interface changed.
- [ ] **10.5 Parse the query string:** `r.URL.Query().Get(...)` + `strconv.Atoi`.
      Decide: missing param → default; non-number or negative → 400 (log level per your 5.4 rule);
      huge page size → cap it. Why must the server cap it rather than trust the client?
- [ ] **10.6 Next / previous links in templ:** how does the page know whether a next page exists?
      (Look up the "fetch one extra row" trick vs a separate `COUNT(*)` query, and the trade-off.)
- [ ] **10.7 Edge cases:** empty table, last page, page past the end (empty list or 404?),
      exactly one full page. Confirm `movies[:10]` is gone and #1 can't come back.
- [ ] **10.8 Tests:** table-driven tests for the query-string parsing (good, missing, junk, negative, huge).
      A `fakeQuerier` test for the handler that checks the params passed to the query.
- [ ] Check: `curl 'localhost:PORT/movies/?page=1'`, then page 2, then a junk value → 400, then a page past the end.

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
