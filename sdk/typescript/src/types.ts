export type JobState =
  | "queued"
  | "scheduled"
  | "running"
  | "succeeded"
  | "failed"
  | "cancelled"
  | "dead";

export interface Job<T = unknown, R = unknown> {
  id: string;
  queue: string;
  name: string;
  payload: T;
  result?: R;
  state: JobState;
  displayState?: string;
  priority: number;
  maxRetries: number;
  attempt: number;
  runAt: string;
  timeoutMs: number;
  idempotencyKey?: string;
  leaseToken?: string;
  leaseExpiresAt?: string;
  workerId?: string;
  lastError?: string;
  cancellationRequested: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface AddOptions {
  queue?: string;
  priority?: number;
  retries?: number;
  delay?: string;
  runAt?: Date | string;
  timeout?: string;
  idempotencyKey?: string;
}

export interface QlyttOptions {
  url: string;
  token?: string;
}

export interface WorkerOptions {
  queue?: string;
  concurrency?: number;
  workerId?: string;
  reconnectMinDelayMs?: number;
  reconnectMaxDelayMs?: number;
}

export interface WorkerJob<T = unknown> extends Job<T> {
  data: T;
  signal: AbortSignal;
}

export type Handler<T = unknown, R = unknown> = (job: WorkerJob<T>) => Promise<R> | R;

export interface ListOptions {
  queue?: string;
  state?: JobState;
  limit?: number;
  offset?: number;
}
