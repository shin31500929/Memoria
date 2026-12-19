import { useEffect, useState } from "react";
import { Link, Navigate, useNavigate, useSearchParams } from "react-router-dom";
import { joinAlbum, previewInvitation } from "../api/albums";
import { errorMessage } from "../api/client";
import type { InvitationPreview } from "../api/types";
import { pendingInvite } from "../auth/AuthContext";
import SiteHeader from "../components/SiteHeader";

/** 招待リンク（/join?code=XXXX）を開いたときの参加画面。招待されたアルバムのタイトルを確認して参加する。 */
function JoinPage() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [code] = useState(() => params.get("code") ?? pendingInvite.get());
  const [preview, setPreview] = useState<InvitationPreview | null>(null);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [displayName, setDisplayName] = useState<string | null>(null);

  useEffect(() => {
    // この画面で参加を確認するため、一覧画面から再度ここへ戻されないようにする。
    // （ログイン前に招待リンクを開いた場合のコード保持は RequireLogin が行う）
    pendingInvite.clear();
  }, []);

  useEffect(() => {
    if (!code) return;
    let cancelled = false;
    previewInvitation(code)
      .then((p) => {
        if (!cancelled) setPreview(p);
      })
      .catch((err) => {
        if (!cancelled) setError(errorMessage(err));
      });
    return () => {
      cancelled = true;
    };
  }, [code]);

  if (!code) {
    // 招待コードなしで開いた場合は、コード入力欄のあるマイプロジェクトへ。
    return <Navigate to="/albums" replace />;
  }

  const join = async () => {
    setError("");
    setSubmitting(true);
    try {
      // 名前が決まっているのはゲスト用・ホスト用のコードだけ。ビュワーはアカウントのユーザー名で参加する。
      const name = preview && preview.role !== "viewer" ? (displayName ?? preview.suggestedName).trim() : "";
      const result = await joinAlbum(code, name);
      navigate(`/albums/${result.album.id}`, { replace: true });
    } catch (err) {
      setError(errorMessage(err));
      setSubmitting(false);
    }
  };

  return (
    <main className="app-page">
      <SiteHeader />
      <section className="panel narrow">
        <p className="eyebrow">YOU ARE INVITED</p>
        {preview ? (
          <>
            <h1 className="page-title">{preview.title}</h1>
            <p className="muted">
              {preview.alreadyMember
                ? "このアルバムにはすでに参加しています。"
                : preview.role === "host"
                  ? `${preview.hostName} さんのアルバムに、ホスト（一緒に編集する人）として招待されています。`
                  : preview.guestName
                  ? `${preview.hostName} さんのアルバムに、${preview.guestName} さんとして招待されています。`
                  : `${preview.hostName} さんのアルバムに招待されています。`}
            </p>
            {!preview.alreadyMember && preview.role !== "viewer" && (
              <label className="field join-name">
                <span>このアルバムでのあなたの名前</span>
                <input
                  value={displayName ?? preview.suggestedName}
                  maxLength={50}
                  onChange={(e) => setDisplayName(e.target.value)}
                />
              </label>
            )}
            {error && <p className="form-error">{error}</p>}
            <button type="button" className="primary-button" disabled={submitting} onClick={join}>
              {submitting ? "参加しています…" : preview.alreadyMember ? "アルバムを開く" : "参加する"}
            </button>
          </>
        ) : error ? (
          <>
            <h1 className="page-title">招待を確認できませんでした</h1>
            <p className="form-error">{error}</p>
            <Link to="/albums" className="text-button">
              マイプロジェクトへ
            </Link>
          </>
        ) : (
          <p className="muted">招待を確認しています…</p>
        )}
      </section>
    </main>
  );
}

export default JoinPage;
