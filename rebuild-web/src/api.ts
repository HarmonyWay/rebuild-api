export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
  ) {
    super(code);
  }
}
export async function api<T>(
  path: string,
  method = "GET",
  body?: unknown,
  signal?: AbortSignal,
): Promise<T> {
  const response = await fetch(`/api/v1${path}`, {
    method,
    credentials: "include",
    signal,
    headers:
      body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!response.ok) {
    const data = await response.json().catch(() => ({}));
    throw new ApiError(response.status, data.error || "internal_error");
  }
  return response.status === 204 ? (undefined as T) : response.json();
}
export type User = {
  id: string;
  email: string;
  timezone: string;
  created_at: string;
};
export function errorMessage(error: unknown) {
  const messages: Record<string, string> = {
    invalid_email: "Проверь адрес электронной почты.",
    invalid_password: "Пароль: от 8 до 72 символов и не более 72 байт.",
    email_taken: "Этот email уже зарегистрирован. Попробуй войти.",
    invalid_credentials: "Неверный email или пароль.",
    rate_limited: "Слишком много попыток. Попробуй немного позже.",
    unauthorized: "Войди, чтобы продолжить.",
  };
  if (error instanceof ApiError)
    return error.status === 429
      ? messages.rate_limited
      : messages[error.code] ||
          "Не удалось выполнить запрос. Попробуй ещё раз.";
  return "Нет связи с сервером. Проверь подключение и повтори попытку.";
}
