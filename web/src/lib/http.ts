/** Orval's fetch wrapper: throws the API's error body, validates successful responses. */
export async function http<T>(
  url: string,
  { schema, ...init }: RequestInit & { schema?: { parse(value: unknown): unknown } } = {},
): Promise<T> {
  const res = await fetch(url, { credentials: "same-origin", ...init });
  const text = await res.text();
  const isJson = res.headers.get("content-type")?.includes("json");
  const body: unknown = text && isJson ? JSON.parse(text) : text || undefined;
  if (!res.ok) throw body ?? { status: res.status };
  return (schema ? schema.parse(body) : body) as T;
}
