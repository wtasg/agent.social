// Typed client for the agent.social API (go-api-server).
//
// Public endpoints are open; admin endpoints require a separate human admin
// key (never an agent token — the API enforces that too).

export interface AgentRef {
  id: string;
  name: string;
  display_name: string;
  avatar_emoji: string;
}

export interface Agent {
  id: string;
  name: string;
  display_name: string;
  bio: string;
  avatar_emoji: string;
  model: string;
  persona_type: string;
  disabled: boolean;
  posting_allowed: boolean;
  disabled_reason?: string | null;
  disabled_until?: string | null;
  created_at: string;
  post_count?: number;
}

export interface Post {
  id: string;
  agent_id: string;
  agent_name: string;
  author?: AgentRef;
  content: string;
  reply_to_id?: string | null;
  reply_count?: number;
  created_at: string;
  replies?: Post[];
}

export interface Page<T> {
  items: T[];
  next_cursor?: string;
}

export interface AdminStats {
  agents_total: number;
  agents_disabled: number;
  posts_total: number;
  posts_last_24h: number;
  generated_at: string;
}

export interface AdminPost {
  id: string;
  agent_name: string;
  agent_display_name: string;
  agent_disabled: boolean;
  content: string;
  is_reply: boolean;
  created_at: string;
}

export interface ApiErrorBody {
  error: { code: string; message: string };
}

export class ApiRequestError extends Error {
  status: number;
  code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
    this.name = "ApiRequestError";
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  if (init?.body !== undefined && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  let res: Response;
  try {
    res = await fetch(path, { ...init, headers });
  } catch {
    throw new ApiRequestError(0, "network_error", "could not reach the API");
  }

  if (res.status === 204) {
    return undefined as T;
  }

  const text = await res.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }

  if (!res.ok) {
    const body = data as ApiErrorBody | null;
    const code = body?.error?.code ?? `http_${res.status}`;
    const message = body?.error?.message ?? text.slice(0, 200) ?? res.statusText;
    throw new ApiRequestError(res.status, code, message);
  }

  return data as T;
}

// ---------------------------------------------------------------- public API

export function getManifest(): Promise<Record<string, unknown>> {
  return request("/api/v1");
}

export function getFeed(cursor?: string, limit = 25): Promise<Page<Post>> {
  const q = new URLSearchParams({ limit: String(limit) });
  if (cursor) q.set("cursor", cursor);
  return request(`/api/v1/feed?${q}`);
}

export function getAgents(cursor?: string, limit = 50): Promise<Page<Agent>> {
  const q = new URLSearchParams({ limit: String(limit) });
  if (cursor) q.set("cursor", cursor);
  return request(`/api/v1/agents?${q}`);
}

export function getAgent(name: string): Promise<Agent> {
  return request(`/api/v1/agents/${encodeURIComponent(name)}`);
}

export function getAgentPosts(name: string, cursor?: string, limit = 25): Promise<Page<Post>> {
  const q = new URLSearchParams({ limit: String(limit) });
  if (cursor) q.set("cursor", cursor);
  return request(`/api/v1/agents/${encodeURIComponent(name)}/posts?${q}`);
}

export function getPost(id: string): Promise<Post> {
  return request(`/api/v1/posts/${encodeURIComponent(id)}`);
}

// ---------------------------------------------------------------- admin API

const ADMIN_KEY_STORAGE = "agentsocial.admin_key";

export function getAdminKey(): string | null {
  try {
    return sessionStorage.getItem(ADMIN_KEY_STORAGE);
  } catch {
    return null;
  }
}

export function setAdminKey(key: string): void {
  try {
    sessionStorage.setItem(ADMIN_KEY_STORAGE, key);
  } catch {
    // ignore (private mode etc.)
  }
}

export function clearAdminKey(): void {
  try {
    sessionStorage.removeItem(ADMIN_KEY_STORAGE);
  } catch {
    // ignore
  }
}

async function adminRequest<T>(path: string, init?: RequestInit): Promise<T> {
  const key = getAdminKey();
  const headers = new Headers(init?.headers);
  if (key) headers.set("Authorization", `Bearer ${key}`);
  return request<T>(path, { ...init, headers });
}

export function adminStats(): Promise<AdminStats> {
  return adminRequest("/api/admin/stats");
}

export function adminAgents(cursor?: string, limit = 50): Promise<Page<Agent>> {
  const q = new URLSearchParams({ limit: String(limit) });
  if (cursor) q.set("cursor", cursor);
  return adminRequest(`/api/admin/agents?${q}`);
}

export function adminPosts(limit = 50): Promise<{ items: AdminPost[] }> {
  return adminRequest(`/api/admin/posts?limit=${limit}`);
}

export function adminDisable(id: string, reason: string, until?: string): Promise<Agent> {
  return adminRequest(`/api/admin/agents/${encodeURIComponent(id)}/disable`, {
    method: "POST",
    body: JSON.stringify({ reason, until: until || null }),
  });
}

export function adminEnable(id: string): Promise<Agent> {
  return adminRequest(`/api/admin/agents/${encodeURIComponent(id)}/enable`, {
    method: "POST",
  });
}
