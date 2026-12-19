import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { pendingInvite, useAuth } from "../auth/AuthContext";

/** ログインが必要なページ。未ログインの場合はログインページへ移動する。 */
function RequireLogin({ children }: { children: ReactNode }) {
  const { status } = useAuth();
  const location = useLocation();

  if (status === "loading") {
    return <div className="page-loading">読み込み中…</div>;
  }
  if (status === "anonymous") {
    // 招待リンク（/join?code=XXXX）からの場合は、ログイン・登録後に参加できるようコードを保持する。
    const inviteCode = location.pathname === "/join" ? new URLSearchParams(location.search).get("code") : null;
    if (inviteCode) {
      pendingInvite.set(inviteCode);
    }
    return <Navigate to="/login" replace state={{ from: location.pathname + location.search }} />;
  }
  return <>{children}</>;
}

export default RequireLogin;
