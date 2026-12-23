import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { errorMessage, publicApi } from "../api/client";
import type { Viewer } from "../api/types";
import { pendingInvite, useAuth } from "../auth/AuthContext";
import SiteHeader from "../components/SiteHeader";

type CompleteResult = { viewer: Viewer };

/**
 * Googleログイン後の初回登録（ユーザー名の設定）。招待コードは任意。
 * 招待されたプロジェクトへの参加は、登録後にマイプロジェクトで行う（ホスト・ゲスト用のコードも同じ流れにするため）。
 */
function RegisterPage() {
  const { reload } = useAuth();
  const navigate = useNavigate();
  const [username, setUsername] = useState("");
  const [invitationCode, setInvitationCode] = useState(pendingInvite.get());
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      await publicApi<CompleteResult>("/registration/complete", {
        username: username.trim(),
      });
      const code = invitationCode.trim();
      if (code) {
        pendingInvite.set(code);
      } else {
        pendingInvite.clear();
      }
      await reload();
      navigate("/albums", { replace: true });
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <main className="app-page">
      <SiteHeader />
      <section className="panel narrow">
        <p className="eyebrow">CREATE YOUR ACCOUNT</p>
        <h1 className="page-title">はじめまして</h1>

        <form className="form" onSubmit={submit}>
          <label className="field">
            <span>ユーザー名（30文字まで）</span>
            <input
              value={username}
              maxLength={30}
              required
              autoFocus
              onChange={(e) => setUsername(e.target.value)}
            />
          </label>
          <label className="field">
            <span>招待コード（お持ちの場合）</span>
            <input
              value={invitationCode}
              placeholder="例：AB23CD45"
              autoComplete="off"
              onChange={(e) => setInvitationCode(e.target.value)}
            />
          </label>
          {error && <p className="form-error">{error}</p>}
          <button type="submit" className="primary-button" disabled={submitting || !username.trim()}>
            {submitting ? "登録しています…" : "登録する"}
          </button>
        </form>
      </section>
    </main>
  );
}

export default RegisterPage;
