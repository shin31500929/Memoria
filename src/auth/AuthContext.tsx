import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { logout as apiLogout, onSessionChange, refreshSession } from "../api/client";
import type { Viewer } from "../api/types";

type AuthState = {
  status: "loading" | "authenticated" | "anonymous";
  viewer: Viewer | null;
  /** 登録完了後などに、Cookieから改めてログイン状態を読み込む。 */
  reload: () => Promise<void>;
  logout: () => Promise<void>;
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [viewer, setViewer] = useState<Viewer | null>(null);
  const [status, setStatus] = useState<AuthState["status"]>("loading");

  const apply = useCallback((v: Viewer | null) => {
    setViewer(v);
    setStatus(v ? "authenticated" : "anonymous");
  }, []);

  const reload = useCallback(async () => {
    try {
      apply(await refreshSession());
    } catch {
      apply(null);
    }
  }, [apply]);

  useEffect(() => {
    onSessionChange(apply);
    void reload();
  }, [apply, reload]);

  const logout = useCallback(async () => {
    await apiLogout();
    apply(null);
  }, [apply]);

  const value = useMemo(() => ({ status, viewer, reload, logout }), [status, viewer, reload, logout]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

// eslint-disable-next-line react-refresh/only-export-components
export function useAuth(): AuthState {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return ctx;
}

const PENDING_INVITE_KEY = "memoria.pendingInvite";

/** ログイン前に招待リンクを開いた場合に、ログイン後まで招待コードを保持する。 */
// eslint-disable-next-line react-refresh/only-export-components
export const pendingInvite = {
  get: () => sessionStorage.getItem(PENDING_INVITE_KEY) ?? "",
  set: (code: string) => sessionStorage.setItem(PENDING_INVITE_KEY, code),
  clear: () => sessionStorage.removeItem(PENDING_INVITE_KEY),
};
