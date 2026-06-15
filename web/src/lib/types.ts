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
  displayState: string;
  priority: number;
  maxRetries: number;
  attempt: number;
  runAt: string;
  timeoutMs: number;
  idempotencyKey?: string;
  leaseExpiresAt?: string;
  workerId?: string;
  lastError?: string;
  cancellationRequested: boolean;
  createdAt: string;
  updatedAt: string;
  startedAt?: string;
  completedAt?: string;
  cancelledAt?: string;
}

export interface JobsResponse {
  jobs: Job[];
}

export interface DashboardSummary {
  total: number;
  queued: number;
  scheduled: number;
  running: number;
  succeeded: number;
  failed: number;
  cancelled: number;
  dead: number;
  successRate: number;
  source: "server" | "visible-jobs";
}

export interface QueueSummary {
  name: string;
  total: number;
  queued: number;
  running: number;
  succeeded: number;
  failed: number;
  dead: number;
}

export interface WorkerSnapshot {
  id: string;
  queue: string;
  concurrency: number;
  available: number;
  active: number;
  connectedAt?: string;
}

export interface EventRecord {
  id: string;
  jobId?: string;
  type: string;
  message: string;
  createdAt: string;
}

export interface SystemInfo {
  version?: string;
  database?: string;
  uiEnabled?: boolean;
  publicUrl?: string;
  leaseDuration?: string;
}

export interface Session {
  authenticated: boolean;
  setupRequired?: boolean;
  csrfToken?: string;
  user?: {
    id: string;
    username: string;
    displayName: string;
    role: string;
  };
}
