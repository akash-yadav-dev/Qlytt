# System Architecture

Qlytt runs as one Go process and one local SQLite database. Applications submit
jobs over REST, and SDK workers consume assignments through WebSocket
connections. The server provides at-least-once delivery using fenced leases.

The browser console never opens SQLite directly. It uses authenticated Go APIs,
keeping the daemon as the only database owner and avoiding cross-process write
contention.
