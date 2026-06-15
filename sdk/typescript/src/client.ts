import { QlyttWorker } from "./worker.js";
import type { AddOptions, Job, ListOptions, QlyttOptions, WorkerOptions } from "./types.js";

export class Qlytt {
  readonly url: string;
  readonly token: string | undefined;

  constructor(options: QlyttOptions) {
    this.url = options.url.replace(/\/$/, "");
    this.token = options.token;
  }

  async add<T, R = unknown>(name: string, payload: T, options: AddOptions = {}): Promise<Job<T, R>> {
    return this.request<Job<T, R>>("POST", "/v1/jobs", {
      name,
      payload,
      ...options,
      runAt: options.runAt instanceof Date ? options.runAt.toISOString() : options.runAt,
    });
  }

  async get<T = unknown, R = unknown>(id: string): Promise<Job<T, R>> {
    return this.request<Job<T, R>>("GET", `/v1/jobs/${encodeURIComponent(id)}`);
  }

  async list(options: ListOptions = {}): Promise<Job[]> {
    const query = new URLSearchParams();
    for (const [key, value] of Object.entries(options)) {
      if (value !== undefined) query.set(key, String(value));
    }
    const response = await this.request<{ jobs: Job[] }>("GET", `/v1/jobs?${query}`);
    return response.jobs;
  }

  async cancel(id: string): Promise<Job> {
    return this.request<Job>("POST", `/v1/jobs/${encodeURIComponent(id)}/cancel`, {});
  }

  async retry(id: string): Promise<Job> {
    return this.request<Job>("POST", `/v1/jobs/${encodeURIComponent(id)}/retry`, {});
  }

  worker(options: WorkerOptions = {}): QlyttWorker {
    const connection: QlyttOptions = this.token
      ? { url: this.url, token: this.token }
      : { url: this.url };
    return new QlyttWorker(connection, options);
  }

  private async request<T>(method: string, path: string, body?: unknown): Promise<T> {
    const headers = new Headers({ Accept: "application/json" });
    if (this.token) headers.set("Authorization", `Bearer ${this.token}`);
    if (body !== undefined) headers.set("Content-Type", "application/json");
    const init: RequestInit = { method, headers };
    if (body !== undefined) init.body = JSON.stringify(body);
    const response = await fetch(this.url + path, init);
    const data: unknown = await response.json();
    if (!response.ok) {
      const message = getErrorMessage(data);
      throw new Error(message ?? `Qlytt returned HTTP ${response.status}`);
    }
    return data as T;
  }
}

function getErrorMessage(value: unknown): string | undefined {
  if (typeof value !== "object" || value === null || !("error" in value)) return undefined;
  const error = (value as { error?: unknown }).error;
  if (typeof error !== "object" || error === null || !("message" in error)) return undefined;
  const message = (error as { message?: unknown }).message;
  return typeof message === "string" ? message : undefined;
}
