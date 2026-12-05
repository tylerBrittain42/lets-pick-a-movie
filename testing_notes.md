# Testing Notes: `handlePostRegisterUser`

The package you want is **`net/http/httptest`**. A handler is just a function
that takes a `ResponseWriter` and a `*Request`, so you can call it directly in
a test without starting a server.

## Read about these in the `httptest` docs

- `httptest.NewRequest`: builds a `*http.Request` you can pass straight to
  your handler.
- `httptest.NewRecorder`: a `ResponseWriter` that records what the handler
  wrote. Afterwards you check its status code and body.
- `httptest.NewServer`: starts a real server. You don't need it here, but it
  helps to know where the boundary is.

## Hard part #1: sending form data

Your handler calls `ParseForm` and reads `r.PostForm`. Some questions to
research:

- What does `ParseForm` need on the request before it will fill `PostForm`?
  Look at which **`Content-Type` header** it checks for.
- How do you build a form-encoded body? Look into `net/url`, especially
  `url.Values` and its `Encode` method, and `strings.NewReader`.
- What happens to `PostForm` if you forget the header? Write that test on
  purpose and watch it fail. You'll learn more from that than from reading.

## Structure

You already wrote a table-driven test in `auth_test.go`, and the same shape
fits here. Think about which inputs to cover:

- missing username
- missing password
- both present
- maybe a body that doesn't parse at all

For each case, what should you assert: just the status code, or the body too?
Asserting on exact error strings makes tests brittle when you change the
wording. Decide whether that trade-off is worth it.

## Hard part #2: the hashing error path

Try writing a test case where `HashPassword` fails. You'll find you can't
easily make that happen, because the handler calls `auth.HashPassword`
directly. That's the same thing your TODO comment is circling ("auth interface
for db?"). Search these terms:

- "dependency injection in Go handlers"
- "handler as a method on a struct"
- "closure that returns `http.HandlerFunc`"

When you add the user repo, this decision becomes very concrete: you don't
want your handler tests hitting a real database. So designing for testability
now and designing for the repo are the same problem.

## Suggested order

1. Write the happy-path and missing-field tests with `httptest`.
2. Leave the error path until you've chosen a design for dependencies.
3. Talk through those dependency options once the first tests are done.

## Side issues spotted in `handle_user.go`

1. `http.Error(w, "unable to hash password: %v", ...)`: what does the client
   actually receive here? Check whether `http.Error` formats strings at all.
2. Status code on hash failure: if hashing fails, is that the client's fault?
   Think about whether a 4xx or a 5xx code fits.
3. `fmt.Print(hashedPassword)`: fine while debugging. Just make sure you
   remember to remove it.
4. Leaking details: even once the formatting works, ask whether internal error
   text belongs in a response to the client or only in your server logs.
