import { Navigate, useSearchParams } from "react-router-dom";
import { pendingInvite } from "../auth/AuthContext";

/**
 * 招待リンク（/join?code=XXXX）の入口。画面は持たず、コードを預けてマイプロジェクトへ移動する。
 * プロジェクトへの追加と「閲覧しますか？」の確認はマイプロジェクトで行う。
 */
function JoinPage() {
  const [params] = useSearchParams();
  const code = params.get("code")?.trim();
  if (code) {
    pendingInvite.set(code);
  }
  return <Navigate to="/albums" replace />;
}

export default JoinPage;
