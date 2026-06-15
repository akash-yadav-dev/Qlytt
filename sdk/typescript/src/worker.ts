import { randomUUID } from "node:crypto";
import WebSocket, { type RawData } from "ws";

import type { Handler, Job, QlyttOptions, WorkerJob, WorkerOptions } from "./types.js";

interface Envelope<T = unknown> {
  type: string;
  version: 1;
  messageId: string;
  data?: T;
}

interface ActiveJob {
  job: Job;
  controller: AbortController;
}

export class QlyttWorker {
  private readonly connection: QlyttOptions;
  private readonly options: Required<WorkerOptions>;
  private readonly handlers = new Map<string, Handler>();
  private readonly active = new Map<string, ActiveJob>();
  private readonly pending = new Map<string, Envelope>();
  private readonly running = new Set<Promise<void>>();
  private socket: WebSocket | undefined;
  private stopped = false;
  private reconnectAttempts = 0;
  private renewTimer: NodeJS.Timeout | undefined;
  private startResolve: (() => void) | undefined;
  private startReject: ((error: Error) => void) | undefined;

  constructor(connection: QlyttOptions, options: WorkerOptions) {
    this.connection = connection;
    this.options = {
      queue: options.queue ?? "default",
      concurrency: options.concurrency ?? 1,
      workerId: options.workerId ?? randomUUID(),
      reconnectMinDelayMs: options.reconnectMinDelayMs ?? 250,
      reconnectMaxDelayMs: options.reconnectMaxDelayMs ?? 10_000,
    };
    if (this.options.concurrency < 1 || this.options.concurrency > 1000) {
      throw new Error("worker concurrency must be between 1 and 1000");
    }
  }

  handle<T = unknown, R = unknown>(name: string, handler: Handler<T, R>): this {
    if (this.handlers.has(name)) throw new Error(`handler already registered for ${name}`);
    this.handlers.set(name, handler as Handler);
    return this;
  }

  start(): Promise<void> {
    if (this.stopped) throw new Error("worker has been stopped");
    if (this.socket) return Promise.resolve();
    const started = new Promise<void>((resolve, reject) => {
      this.startResolve = resolve;
      this.startReject = reject;
    });
    this.connect();
    return started;
  }

  async stop(): Promise<void> {
    this.stopped = true;
    if (this.renewTimer) clearInterval(this.renewTimer);
    for (const active of this.active.values()) active.controller.abort("worker stopped");
    this.socket?.close(1000, "worker stopped");
    await Promise.allSettled([...this.running]);
  }

  private connect(): void {
    const wsURL = new URL(this.connection.url);
    wsURL.protocol = wsURL.protocol === "https:" ? "wss:" : "ws:";
    wsURL.pathname = "/v1/workers";
    const headers: Record<string, string> = {};
    if (this.connection.token) headers.Authorization = `Bearer ${this.connection.token}`;
    const socket = new WebSocket(wsURL, { headers });
    this.socket = socket;

    socket.on("open", () => {
      this.reconnectAttempts = 0;
      this.send("worker.register", {
        workerId: this.options.workerId,
        queue: this.options.queue,
        concurrency: this.options.concurrency,
        jobTypes: [...this.handlers.keys()],
      });
    });
    socket.on("message", (raw) => this.onMessage(raw));
    socket.on("error", (error) => {
      if (this.startReject) {
        this.startReject(error);
        this.startReject = undefined;
      }
    });
    socket.on("close", () => {
      if (this.socket === socket) this.socket = undefined;
      if (!this.stopped) this.scheduleReconnect();
    });
  }

  private onMessage(raw: RawData): void {
    let message: Envelope;
    try {
      message = JSON.parse(raw.toString()) as Envelope;
    } catch {
      return;
    }
    if (message.version !== 1) return;
    if (message.type === "worker.registered") {
	  const hello = message.data as { leaseDuration?: string } | undefined;
      this.startResolve?.();
      this.startResolve = undefined;
      this.startReject = undefined;
      for (const pending of this.pending.values()) this.write(pending);
      this.sendCapacity();
	  if (this.renewTimer) clearInterval(this.renewTimer);
	  const leaseMs = parseDurationMillis(hello?.leaseDuration ?? "30s");
	  this.renewTimer = setInterval(() => this.renewLeases(), Math.max(500, Math.floor(leaseMs / 3)));
      return;
    }
    if (message.type === "ack") {
      const data = message.data as { refMessageId?: string } | undefined;
      if (data?.refMessageId) this.pending.delete(data.refMessageId);
      return;
    }
    if (message.type === "error") {
      this.pending.delete(message.messageId);
      return;
    }
    if (message.type === "job.cancel") {
      const data = message.data as { jobId: string };
      this.active.get(data.jobId)?.controller.abort("job cancelled");
      return;
    }
    if (message.type === "job.assign") {
      const data = message.data as { job: Job };
      const execution = this.execute(data.job);
      this.running.add(execution);
      void execution.finally(() => this.running.delete(execution));
    }
  }

  private async execute(job: Job): Promise<void> {
    if (!job.leaseToken || this.active.has(job.id)) return;
    const controller = new AbortController();
    this.active.set(job.id, { job, controller });
    this.send("job.start", this.eventData(job));
    const timeout = setTimeout(() => controller.abort("job timeout"), job.timeoutMs);
    try {
      const handler = this.handlers.get(job.name);
      if (!handler) throw new Error(`no handler registered for ${job.name}`);
      const workerJob = Object.assign({}, job, { data: job.payload, signal: controller.signal }) as WorkerJob;
      const result = await handler(workerJob);
      this.sendReliable("job.complete", { ...this.eventData(job), result: result ?? null });
    } catch (error) {
      const message = error instanceof Error ? `${error.name}: ${error.message}` : String(error);
      this.sendReliable("job.fail", { ...this.eventData(job), error: message });
    } finally {
      clearTimeout(timeout);
      this.active.delete(job.id);
      this.sendCapacity();
    }
  }

  private renewLeases(): void {
    if (this.active.size === 0) return;
    const jobs = [...this.active.values()].map(({ job }) => this.eventData(job));
    this.sendReliable("lease.renew", { jobs });
  }

  private sendCapacity(): void {
    this.send("worker.capacity", {
      available: Math.max(0, this.options.concurrency - this.active.size),
    });
  }

  private eventData(job: Job): { jobId: string; attempt: number; leaseToken: string } {
    return { jobId: job.id, attempt: job.attempt, leaseToken: job.leaseToken ?? "" };
  }

  private send(type: string, data: unknown): void {
    this.write({ type, version: 1, messageId: randomUUID(), data });
  }

  private sendReliable(type: string, data: unknown): void {
    const message: Envelope = { type, version: 1, messageId: randomUUID(), data };
    this.pending.set(message.messageId, message);
    this.write(message);
  }

  private write(message: Envelope): void {
    if (this.socket?.readyState === WebSocket.OPEN) this.socket.send(JSON.stringify(message));
  }

  private scheduleReconnect(): void {
    const base = Math.min(
      this.options.reconnectMaxDelayMs,
      this.options.reconnectMinDelayMs * 2 ** this.reconnectAttempts++,
    );
    const delay = Math.floor(Math.random() * base);
    setTimeout(() => {
      if (!this.stopped && !this.socket) this.connect();
    }, delay);
  }
}

function parseDurationMillis(value: string): number {
  const match = /^(\d+(?:\.\d+)?)(ms|s|m|h)$/.exec(value);
  if (!match) return 30_000;
  const amount = Number(match[1]);
  const unit = match[2];
  if (unit === "ms") return amount;
  if (unit === "s") return amount * 1_000;
  if (unit === "m") return amount * 60_000;
  return amount * 3_600_000;
}
