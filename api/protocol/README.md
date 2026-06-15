# Worker protocol V1

Workers connect to `/v1/workers` with a bearer token and exchange JSON
envelopes containing `type`, `version`, `messageId`, and `data`.

Client messages: `worker.register`, `worker.capacity`, `job.start`,
`lease.renew`, `job.complete`, and `job.fail`.

Server messages: `worker.registered`, `job.assign`, `job.cancel`, `ack`, and
`error`. State-changing job messages carry the job ID, attempt, and lease token.
Completion from an older lease is rejected with `stale_lease`.
