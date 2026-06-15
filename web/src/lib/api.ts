import type {
  DashboardSummary,
  EventRecord,
  Job,
  JobsResponse,
  JobState,
  QueueSummary,
  Session,
  SystemInfo,
  WorkerSnapshot
} from "./types";

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code?: string
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Accept", "application/json");
  if (init.body !== undefined) headers.set("Content-Type", "application/json");
	if (typeof document !== "undefined" && init.method && !["GET", "HEAD", "OPTIONS"].includes(init.method.toUpperCase())) {
		const csrf = document.cookie.split("; ").find((item) => item.startsWith("qlytt_csrf="))?.split("=").slice(1).join("=");
		if (csrf) headers.set("X-CSRF-Token", decodeURIComponent(csrf));
	}
  const response = await fetch(path, {
    ...init,
    headers,
    credentials: "same-origin",
    cache: "no-store"
  });
  const contentType = response.headers.get("content-type") ?? "";
  const data = contentType.includes("application/json") ? await response.json() : await response.text();
  if (!response.ok) {
    const error = typeof data === "object" && data !== null && "error" in data
      ? (data as { error?: { code?: string; message?: string } }).error
      : undefined;
    throw new ApiError(error?.message ?? `Request failed with HTTP ${response.status}`, response.status, error?.code);
  }
  return data as T;
}

export interface ListJobsOptions {
  queue?: string;
  state?: JobState;
  limit?: number;
  offset?: number;
}

export async function listJobs(options: ListJobsOptions = {}): Promise<Job[]> {
  const query = new URLSearchParams();
  Object.entries(options).forEach(([key, value]) => {
    if (value !== undefined && value !== "") query.set(key, String(value));
  });
  const response = await request<JobsResponse>(`/v1/jobs?${query}`);
  return response.jobs;
}

export function getJob(id: string): Promise<Job> {
  return request<Job>(`/v1/jobs/${encodeURIComponent(id)}`);
}

export function cancelJob(id: string): Promise<Job> {
  return request<Job>(`/v1/jobs/${encodeURIComponent(id)}/cancel`, { method: "POST", body: "{}" });
}

export function retryJob(id: string): Promise<Job> {
  return request<Job>(`/v1/jobs/${encodeURIComponent(id)}/retry`, { method: "POST", body: "{}" });
}

export async function getSummary(): Promise<DashboardSummary> {
  try {
    return await request<DashboardSummary>("/v1/dashboard/summary");
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 404) throw error;
    const jobs = await listJobs({ limit: 200 });
    const counts = jobs.reduce<Record<JobState, number>>(
      (result, job) => ({ ...result, [job.state]: result[job.state] + 1 }),
      { queued: 0, scheduled: 0, running: 0, succeeded: 0, failed: 0, cancelled: 0, dead: 0 }
    );
    const finished = counts.succeeded + counts.failed + counts.dead;
    return {
      total: jobs.length,
      ...counts,
      successRate: finished === 0 ? 0 : counts.succeeded / finished,
      source: "visible-jobs"
    };
  }
}

export async function getQueues(): Promise<QueueSummary[]> {
  try {
    return await request<QueueSummary[]>("/v1/queues");
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 404) throw error;
    const jobs = await listJobs({ limit: 200 });
    const queues = new Map<string, QueueSummary>();
    for (const job of jobs) {
      const queue = queues.get(job.queue) ?? {
        name: job.queue,
        total: 0,
        queued: 0,
        running: 0,
        succeeded: 0,
        failed: 0,
        dead: 0
      };
      queue.total += 1;
      if (job.state === "queued" || job.state === "scheduled") queue.queued += 1;
      if (job.state === "running") queue.running += 1;
      if (job.state === "succeeded") queue.succeeded += 1;
      if (job.state === "failed") queue.failed += 1;
      if (job.state === "dead") queue.dead += 1;
      queues.set(job.queue, queue);
    }
    return [...queues.values()].sort((a, b) => a.name.localeCompare(b.name));
  }
}

export function getWorkers(): Promise<WorkerSnapshot[]> {
  return request<WorkerSnapshot[]>("/v1/workers");
}

export async function getEvents(): Promise<EventRecord[]> {
  try {
    return await request<EventRecord[]>("/v1/events");
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) return [];
    throw error;
  }
}

export function getSystemInfo(): Promise<SystemInfo> {
  return request<SystemInfo>("/v1/system/info");
}

export function getSession(): Promise<Session> {
  return request<Session>("/v1/auth/session");
}

export function login(username: string, password: string): Promise<Session> {
  return request<Session>("/v1/auth/login", {
    method: "POST",
    body: JSON.stringify({ username, password })
  });
}

export function setup(input: { setupToken: string; displayName: string; username: string; password: string }): Promise<Session> {
  return request<Session>("/v1/auth/setup", { method: "POST", body: JSON.stringify(input) });
}

export function logout(csrfToken?: string): Promise<void> {
  return request<void>("/v1/auth/logout", {
    method: "POST",
    headers: csrfToken ? { "X-CSRF-Token": csrfToken } : undefined,
    body: "{}"
  });
}
