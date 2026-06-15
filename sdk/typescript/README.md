# @qlytt/client

TypeScript client and worker runtime for Qlytt. Requires Node.js 20 or newer.

```ts
import { Qlytt } from "@qlytt/client";

const qlytt = new Qlytt({ url: "http://localhost:8787" });
await qlytt.add("send-email", { to: "user@example.com" });

const worker = qlytt.worker({ queue: "default", concurrency: 4 });
worker.handle("send-email", async (job) => {
  await sendEmail(job.data.to, { signal: job.signal });
});
await worker.start();
```

Handlers must be idempotent because Qlytt provides at-least-once delivery.
