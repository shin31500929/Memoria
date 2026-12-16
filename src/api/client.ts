import type { Viewer } from "./types";

const API_BASE = "/api/v1";

/** APIのエラー。codeはバックエンドのエラーコード（INVITATION_INVALID など）。 */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly field?: string;

  constructor(status: number, code: string, message: string, field?: string) {
    super(message);
    this.status = status;
    this.code = code;
    this.field = field;
  }
}

type Envelope<T> = {
  status: "ok" | "error";
  code?: string;
  message?: string;
  data?: T;
};

type SessionData = {
  accessToken: string;
  expiresAt: string;
  viewer: Viewer;
};

// Access Tokenはメモリにのみ保持する（XSSで盗まれにくくするため、localStorageには保存しない）。
// ページを再読み込みした場合はHttpOnly CookieのRefresh Tokenから再発行する。
let accessToken: string | null = null;
let accessTokenExpiresAt = 0;
let refreshing: Promise<Viewer | null> | null = null;
let sessionListener: ((viewer: Viewer | null) => void) | null = null;

/** ログイン状態が変わったときに呼ばれる関数を登録する。 */
export function onSessionChange(listener: (viewer: Viewer | null) => void) {
  sessionListener = listener;
}

function clearSession() {
  accessToken = null;
  accessTokenExpiresAt = 0;
}

async function parse<T>(res: Response): Promise<T> {
  if (res.status === 204) {
    return undefined as T;
  }
  let body: Envelope<T> | null = null;
  try {
    body = (await res.json()) as Envelope<T>;
  } catch {
    body = null;
  }
  if (!res.ok || body?.status === "error") {
    const field = (body?.data as { field?: string } | undefined)?.field;
    throw new ApiError(res.status, body?.code ?? "UNKNOWN", body?.message ?? res.statusText, field);
  }
  return body?.data as T;
}

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

async function requestRefresh(): Promise<Viewer | null> {
  for (let attempt = 0; attempt < 3; attempt++) {
    const res = await fetch(`${API_BASE}/auth/refresh`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: "{}",
      credentials: "same-origin",
    });
    if (res.status === 409) {
      // 別のタブが直前に更新した。Cookieは更新済みなので少し待って再試行する。
      await sleep(200 * (attempt + 1));
      continue;
    }
    if (res.status === 401) {
      clearSession();
      return null;
    }
    const data = await parse<SessionData>(res);
    accessToken = data.accessToken;
    accessTokenExpiresAt = new Date(data.expiresAt).getTime();
    return data.viewer;
  }
  clearSession();
  return null;
}

/**
 * Refresh TokenでAccess Tokenを更新する。同時に呼ばれても1回にまとめ、
 * 対応ブラウザではWeb Locksで複数タブ間でも直列化する。
 */
export function refreshSession(): Promise<Viewer | null> {
  if (!refreshing) {
    const run = () => requestRefresh();
    const task =
      typeof navigator !== "undefined" && navigator.locks
        ? navigator.locks.request("memoria-refresh", run)
        : run();
    refreshing = task.finally(() => {
      refreshing = null;
    });
  }
  return refreshing;
}

async function ensureToken(): Promise<string | null> {
  // 期限の30秒前には更新しておく。
  if (accessToken && Date.now() < accessTokenExpiresAt - 30_000) {
    return accessToken;
  }
  const viewer = await refreshSession();
  sessionListener?.(viewer);
  return accessToken;
}

type RequestOptions = {
  method?: string;
  json?: unknown;
  form?: FormData;
};

/** 認証付きでAPIを呼び出す。401の場合は一度だけトークンを更新して再試行する。 */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const send = async (token: string | null) => {
    const headers: Record<string, string> = { Accept: "application/json" };
    if (token) {
      headers.Authorization = `Bearer ${token}`;
    }
    let body: BodyInit | undefined;
    if (options.json !== undefined) {
      headers["Content-Type"] = "application/json";
      body = JSON.stringify(options.json);
    } else if (options.form) {
      body = options.form;
    }
    return fetch(`${API_BASE}${path}`, {
      method: options.method ?? (body ? "POST" : "GET"),
      headers,
      body,
      credentials: "same-origin",
    });
  };

  let res = await send(await ensureToken());
  if (res.status === 401) {
    const viewer = await refreshSession();
    sessionListener?.(viewer);
    if (!viewer) {
      throw new ApiError(401, "UNAUTHORIZED", "ログインしてください");
    }
    res = await send(accessToken);
  }
  return parse<T>(res);
}

/** 認証不要（Cookieで認証する）APIを呼び出す。 */
export async function publicApi<T>(path: string, json: unknown): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify(json),
    credentials: "same-origin",
  });
  return parse<T>(res);
}

export async function logout(): Promise<void> {
  try {
    await fetch(`${API_BASE}/auth/logout`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: "{}",
      credentials: "same-origin",
    });
  } finally {
    clearSession();
    sessionListener?.(null);
  }
}

/** Googleログインを開始する（バックエンドがGoogleの認証画面へリダイレクトする）。 */
export function startGoogleLogin() {
  window.location.assign(`${API_BASE}/auth/google`);
}

/** エラーを画面表示用の日本語メッセージに変換する。 */
export function errorMessage(err: unknown): string {
  if (!(err instanceof ApiError)) {
    return "通信に失敗しました。時間をおいて再度お試しください。";
  }
  switch (err.code) {
    case "INVITATION_INVALID":
      return "招待コードが正しくありません。";
    case "INVITATION_EXPIRED":
      return "招待コードの有効期限が切れています。ホストに新しいコードを発行してもらってください。";
    case "USERNAME_TAKEN":
      return "このユーザー名は既に使われています。";
    case "REGISTRATION_SESSION_EXPIRED":
    case "REGISTRATION_SESSION_USED":
      return "登録の有効期限が切れました。もう一度Googleでログインしてください。";
    case "RATE_LIMITED":
      return "試行回数が多すぎます。しばらく待ってから再度お試しください。";
    case "LIMIT_EXCEEDED":
      return "登録できる上限に達しています。";
    case "UNSUPPORTED_PHOTO":
      return "JPEG・PNG・WebP形式の10MB以下の画像を選んでください。";
    case "FORBIDDEN":
      return "この操作はホストのみ行えます。";
    case "NOT_FOUND":
      return "プロジェクトが見つかりません。";
    case "UNAUTHORIZED":
      return "ログインしてください。";
    case "VALIDATION_ERROR":
      return err.message || "入力内容を確認してください。";
    default:
      return "エラーが発生しました。時間をおいて再度お試しください。";
  }
}
