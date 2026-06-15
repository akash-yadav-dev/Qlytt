# Console Authentication

Every installation owns its account and sessions in the local SQLite database.
There is no central Qlytt identity service.

- The first owner requires a one-time setup token printed at startup.
- Passwords are hashed with Argon2id using a unique salt.
- Session and CSRF tokens use cryptographically secure random values.
- Only token hashes are stored in SQLite.
- Session cookies are `HttpOnly` and `SameSite=Strict`.
- HTTPS public URLs enable the `Secure` cookie attribute.
- Mutating session-authenticated API calls require a matching CSRF header and
  cookie.
- Login failures are rate-limited per remote address and username.

`QLYTT_TOKEN` remains a separate bearer credential for SDK and CLI access.
Operators must use a long random value and must not expose metrics publicly
without reverse-proxy protection.
