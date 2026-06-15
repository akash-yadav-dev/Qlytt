import { Qlytt } from "@qlytt/client";

const qlytt = new Qlytt({
  url: process.env.QLYTT_URL ?? "http://localhost:8787",
  token: process.env.QLYTT_TOKEN,
});

const worker = qlytt.worker({ queue: "default", concurrency: 2 });

worker.handle<{ url: string }>("scan-site", async (job) => {
  const response = await fetch(job.data.url, { signal: job.signal });
  return { status: response.status, contentType: response.headers.get("content-type") };
});

await worker.start();

const job = await qlytt.add(
  "scan-site",
  { url: "https://example.com" },
  { retries: 3, timeout: "30s", idempotencyKey: `example-${Date.now()}` },
);

console.log(`enqueued ${job.id}`);
