# Auth notes

Using sessions and cookies in database

## session

Associated info about the session

### session id

- key-value pair to associate with a given user session
- should be easilly fingerprinted
- often represnted with hexadecimal encoding
- Fixed parts(ie: id) count against entropy
- **Recommended to use session id generation provided by your langauage or framework**

Requirements:

- **Simply an identifer on the client side**
- **must** have at least 64 bits of entropy
- A CSPRNG **must** be used to generate session ids
- 16 hexadecimal character minimum
- session id content must be meaningless

### session informatoin

Information can be stored, but must be stored on the server side. This can include things such as:

- ip
- user agent
- account id
- last login
- timeout
- role
- privilage
- access rights

## implementation

Many ways to implement:

- cookies(in http header)
- url parameters
- url arguements
- body requirements(on post)

Whatever you choose should allow setting properties such as token expiration dates

**My case** will be using cookies

## Cookie specific attributes

- Secure: only send cookies throught https
- HttpOnly: does not allow scripts to access the cookies. This helps prevent xss attacks
- SameSite: prevents cross site requests
- Cookie names should use prefixes to bind security properties at the browser level.
  - `__Host-` is recommended for session ids
  - example: `Set-Cookie: __Host-SessionID=<value>; Secure; HttpOnly; SameSite=Strict; Path=/`
- Expire and Max-Age(recc): prevent cookies from living forever
  - not specifying either of these causes loss of persistence, BUT this is not guaranteed.
- consider idle vs absolute vs renewal timeout

## DO

- consider renewals
- regenerate session id after any privilege level change

## DO NOT

- store session ids in local storage or session storage. These are accessible to js executing with the same origin

## Investigate

identifer and secret verifier split

## Links

https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html
