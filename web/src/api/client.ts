const API_BASE = import.meta.env.VITE_API_BASE ?? 'http://localhost:8080';

type RequestOptions = RequestInit & { token?: string };

export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers = new Headers(options.headers ?? {});
  headers.set('Content-Type', 'application/json');
  if (options.token) {
    headers.set('Authorization', `Bearer ${options.token}`);
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const message = (data as { error?: string }).error ?? `Request failed: ${res.status}`;
    throw new Error(message);
  }
  return data as T;
}

export { API_BASE };
