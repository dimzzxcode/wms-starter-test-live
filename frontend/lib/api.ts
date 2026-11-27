// Helper memanggil warehouse-service.
// Backend membalas {"data": ...} saat sukses dan {"error": "..."} saat gagal;
// helper ini membuka "data" dan melempar ApiError untuk yang gagal.

export const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8000";

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function minta<T>(path: string, init?: RequestInit): Promise<T> {
  let resp: Response;
  try {
    resp = await fetch(`${API_URL}${path}`, init);
  } catch {
    throw new ApiError("Backend tidak bisa dihubungi. Sudah menjalankan backend?", 0);
  }
  const body = await resp.json().catch(() => null);
  if (!resp.ok) {
    throw new ApiError(body?.error ?? `HTTP ${resp.status}`, resp.status);
  }
  return body?.data as T;
}

export function apiGet<T>(path: string, init?: Pick<RequestInit, "signal">): Promise<T> {
  return minta<T>(path, init);
}

export function apiPost<T>(path: string, data?: unknown, init?: Pick<RequestInit, "signal">): Promise<T> {
  return minta<T>(path, {
    ...init,
    method: "POST",
    headers: data === undefined ? undefined : { "Content-Type": "application/json" },
    body: data === undefined ? undefined : JSON.stringify(data),
  });
}
