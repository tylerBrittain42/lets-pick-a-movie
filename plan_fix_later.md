# Fix later

Bugs and issues noticed during the HTTP refactor. Each entry has a hint for
what to research, not a solution.

---

## Bugs

### 1. `handleAllMovies` panics with fewer than 10 movies
- **Where:** `internal/server/handle_movie.go:41`, `movies[:10]`
- **What happens:** if the query returns fewer than 10 movies, slicing to `[:10]`
  is out of range and the request panics.
- **Research:** Go slice bounds rules. The `todo: paginate movies` comment
  above the handler is related, since pagination would replace the hardcoded 10.
- **Plan:** full fix is Step 10 (pagination) in `plan_http_refactor.md`. A quick bounds guard
  is fine in the meantime.
- [ ] Fixed

### 2. Register redirect re-sends the POST (308) → 405
- **Where:** `internal/server/handle_user.go:66`, `http.StatusPermanentRedirect`
- **What happens:** a 308 tells the browser to repeat the **same method**, so
  after a successful register it sends a **POST** to `/users/login`, which only
  has a `GET` route. The user sees 405 Method Not Allowed.
- **Research:** "Post/Redirect/Get" pattern, HTTP `303 See Other` vs `302` vs `307`/`308`.
- **Note:** `handle_user_test.go:70-71` asserts on 308, so the test needs updating too.
- [ ] Fixed

---

## Smaller issues

### 3. DB connection string printed at startup
- **Where:** `main.go:30`, `fmt.Print(dbUrl)`
- **What happens:** prints the connection string on every start (and has no newline,
  so it runs into the next log line). Fine for local SQLite, but a bad habit if it
  ever becomes a real DB URL with credentials.
- **Research:** already in `plan_http_refactor.md` Step 3. Remove it when writing `run`.
- [x] Fixed (removed in Step 3)

### 4. Internal error details sent to the client
- **Where:** `internal/server/handle_user.go:62`, the response body includes `err`
- **What happens:** raw database error text goes to the browser. That's useful when
  debugging, but it leaks internals and confuses users.
- **Research:** log the detailed error on the server side and return a generic message
  (ties in with `log/slog` in Step 5).
- [x] Fixed (Step 5.4, all handlers log the error and send a generic 500; commit f0289de)

### 5. Usernames can collide with fixed routes
- **Where:** `internal/server/routes.go`, where `GET /{userName}` sits next to
  `GET /login`, `GET /register` and `GET /compare` under `/users/`
- **What happens:** the routing works (the most specific pattern wins), but a user
  named `login`, `register` or `compare` could never reach their own profile page.
- **Research:** "reserved usernames", or give profiles their own URL prefix. Decide
  before registration goes live.
- [ ] Fixed

### 6. Missing movie returns 500 instead of 404
- **Where:** `internal/server/handle_movie.go`, `handleSingleMovie`, where the `GetMovie` error is handled
- **What happens:** when no movie matches, `GetMovie` returns `sql.ErrNoRows`, and the
  handler treats it like any other failure and answers **500 Internal Server Error**.
  "Not found" should be **404**, and only real DB failures should be 500.
- **Research:** `errors.Is` with `sql.ErrNoRows`. `handlePostRegisterUser` already
  does this, so use it as your example. Also: should the 404 page be a templ page rather than plain text?
- [x] Fixed (Step 5.4, commit f0289de; 404 is still plain text, not a templ page)

### 7. Send logs to stderr, not stdout
- **Where:** `internal/server/middleware.go` (`fmt.Printf` request logs), `main.go` / `run`
  (startup and error messages), and the error `main` prints when `run` fails
- **What happens:** logs are written to **stdout** for now (a deliberate choice). Logs and errors are
  diagnostics, so by convention they belong on **stderr**: they stay visible when stdout is
  redirected or piped, and tools like systemd and Docker expect them there.
- **Note:** the `log` package writes to **stderr by default**, so `log.*` calls aren't on stdout
  unless you've changed that. Check with `go run . 2>/dev/null` (shows only stdout).
- **When:** Step 5 of `plan_http_refactor.md`, when switching to `log/slog`. Choose the output
  when creating the logger, and pass `stderr` into `run` as an `io.Writer` (as the article does).
- [x] Fixed (Step 5.5, 2026-12-17; `main` builds the logger on stderr and passes `*slog.Logger` to `run`
  instead of an `io.Writer`, a change from the article)

### 8. Movie names are unescaped twice
- **Where:** `internal/server/handle_movie.go`, `handleSingleMovie`, the `url.PathUnescape` call
- **What happens:** `ServeMux` already unescapes `{movieName}` before the handler runs
  (`/movies/The%20Matrix` → `PathValue` is `"The Matrix"`). The handler unescapes again. Harmless
  for most titles, but a title containing `%` breaks: `/movies/100%25` → `PathValue` `"100%"` →
  `PathUnescape` fails → **400**.
- **Why tests missed it:** the handler tests call the handler directly and set an *escaped* path value
  by hand with `SetPathValue`, which the real mux never does. Only a test through a mux catches it
  (Step 7, router-level tests).
- **Research:** `net/http` `ServeMux` docs, how wildcard segments are matched and decoded.
  Then decide what the handler still needs to do with the name.
- **Test:** `TestSingleMovieThroughMuxPercentInTitle` in `handle_movie_test.go` (no longer skipped).
- [x] Fixed (Step 5.5b, 2026-12-20, commit 8963ef4)
