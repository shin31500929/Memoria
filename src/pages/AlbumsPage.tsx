import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { createAlbum, joinAlbum, leaveAlbum, listAlbums } from "../api/albums";
import { errorMessage } from "../api/client";
import { roleLabels, type Album } from "../api/types";
import { pendingInvite } from "../auth/AuthContext";
import InviteDialog from "../components/InviteDialog";
import SiteHeader from "../components/SiteHeader";
import AlbumPdfExport from "../features/pdf/AlbumPdfExport";

/** ログイン後のトップ：参加しているプロジェクトの一覧・作成・参加。 */
function AlbumsPage() {
  const navigate = useNavigate();
  const [albums, setAlbums] = useState<Album[] | null>(null);
  const [loadError, setLoadError] = useState("");

  // PDF を作成中のプロジェクト。空なら作成していない。
  const [exportingId, setExportingId] = useState("");

  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [createError, setCreateError] = useState("");
  const [creating, setCreating] = useState(false);

  const [code, setCode] = useState("");
  const [joinError, setJoinError] = useState("");
  const [joining, setJoining] = useState(false);
  const [inviteError, setInviteError] = useState("");
  // 閲覧の確認・名前の設定を表示しているプロジェクト。
  const [entering, setEntering] = useState<{ album: Album; step: "confirm" | "name" } | null>(null);
  const started = useRef(false);

  const load = useCallback(
    () =>
      listAlbums()
        .then(setAlbums)
        .catch((err) => setLoadError(errorMessage(err))),
    [],
  );

  useEffect(() => {
    // 開発時のStrictModeで2回実行されても、招待コードでの参加は1回だけにする。
    if (started.current) return;
    started.current = true;

    const start = async () => {
      // 招待リンクから来た場合は、先にプロジェクトを追加してから一覧を表示する。
      const invite = pendingInvite.get();
      if (invite) {
        try {
          const { album } = await joinAlbum(invite);
          setEntering({ album, step: "confirm" });
        } catch (err) {
          setInviteError(errorMessage(err));
          setCode(invite);
        } finally {
          pendingInvite.clear();
        }
      }
      await load();
    };
    void start();
  }, [load]);

  const create = async (e: FormEvent) => {
    e.preventDefault();
    setCreateError("");
    setCreating(true);
    try {
      const album = await createAlbum(title.trim(), description.trim());
      navigate(`/albums/${album.id}/edit`);
    } catch (err) {
      setCreateError(errorMessage(err));
    } finally {
      setCreating(false);
    }
  };

  const join = async (e: FormEvent) => {
    e.preventDefault();
    setJoinError("");
    setJoining(true);
    try {
      const result = await joinAlbum(code.trim());
      setCode("");
      setInviteError("");
      setEntering({ album: result.album, step: "confirm" });
      await load();
    } catch (err) {
      setJoinError(errorMessage(err));
    } finally {
      setJoining(false);
    }
  };

  const leave = async (album: Album) => {
    if (!window.confirm(`「${album.title}」から退出しますか？再度参加するには招待コードが必要です。`)) return;
    setLoadError("");
    try {
      await leaveAlbum(album.id);
      setAlbums((list) => list?.filter((a) => a.id !== album.id) ?? null);
    } catch (err) {
      setLoadError(errorMessage(err));
    }
  };

  return (
    <main className="app-page">
      <SiteHeader />

      <section className="dashboard">
        <div className="dashboard-main">
          <p className="eyebrow">MY PROJECTS</p>
          <h1 className="page-title">マイプロジェクト</h1>

          {inviteError && <p className="form-error">招待されたプロジェクトを追加できませんでした。{inviteError}</p>}
          {loadError && <p className="form-error">{loadError}</p>}
          {albums === null && !loadError && <p className="muted">読み込み中…</p>}
          {albums?.length === 0 && (
            <p className="muted empty-state">
              まだプロジェクトがありません。新しく作成するか、招待コードで参加しましょう。
            </p>
          )}

          <ul className="album-list">
            {albums?.map((album) => (
              <li key={album.id} className="album-card">
                <Link
                  to={`/albums/${album.id}`}
                  className="album-card-link"
                  onClick={(e) => {
                    // 「戻る」を選んだなどで名前が未設定なら、開く前に設定してもらう。
                    if (album.nameConfirmed) return;
                    e.preventDefault();
                    setEntering({ album, step: "name" });
                  }}
                >
                  <span className={`role-badge ${album.role}`}>{roleLabels[album.role]}</span>
                  <h2>{album.title}</h2>
                  <span className="album-card-meta">
                    {album.hostName} さんのプロジェクト · {album.memberCount}人が参加
                  </span>
                </Link>
                <div className="album-card-actions">
                  {album.role === "host" && (
                    <Link to={`/albums/${album.id}/edit`} className="secondary-button small">
                      編集する
                    </Link>
                  )}
                  <button
                    type="button"
                    className="secondary-button small"
                    disabled={exportingId !== ""}
                    onClick={() => {
                      setLoadError("");
                      setExportingId(album.id);
                    }}
                  >
                    {exportingId === album.id ? "PDFを作成中…" : "PDFで保存"}
                  </button>
                  {album.role !== "host" && (
                    <button type="button" className="text-button" onClick={() => leave(album)}>
                      退出する
                    </button>
                  )}
                </div>
              </li>
            ))}
          </ul>
          {exportingId && (
            <AlbumPdfExport
              key={exportingId}
              albumId={exportingId}
              onDone={(error) => {
                setExportingId("");
                setLoadError(error);
              }}
            />
          )}
        </div>

        <aside className="dashboard-side">
          <form className="panel form" onSubmit={create}>
            <h2 className="panel-title">新しいプロジェクトを作成</h2>
            <p className="muted small">作成したプロジェクトでは、あなたがホストになります。</p>
            <label className="field">
              <span>タイトル</span>
              <input value={title} maxLength={100} required onChange={(e) => setTitle(e.target.value)} />
            </label>
            <label className="field">
              <span>ひとこと（任意）</span>
              <textarea
                value={description}
                maxLength={500}
                rows={3}
                onChange={(e) => setDescription(e.target.value)}
              />
            </label>
            {createError && <p className="form-error">{createError}</p>}
            <button type="submit" className="primary-button" disabled={creating || !title.trim()}>
              {creating ? "作成しています…" : "作成する"}
            </button>
          </form>

          <form className="panel form" onSubmit={join}>
            <h2 className="panel-title">招待コードで参加</h2>
            <label className="field">
              <span>招待コード</span>
              <input
                value={code}
                placeholder="例：AB23CD45"
                autoComplete="off"
                required
                onChange={(e) => setCode(e.target.value)}
              />
            </label>
            {joinError && <p className="form-error">{joinError}</p>}
            <button type="submit" className="secondary-button" disabled={joining || !code.trim()}>
              {joining ? "確認しています…" : "参加する"}
            </button>
          </form>
        </aside>
      </section>

      {entering && (
        <InviteDialog
          album={entering.album}
          initialStep={entering.step}
          onOpen={() => navigate(`/albums/${entering.album.id}`)}
          onClose={() => setEntering(null)}
        />
      )}
    </main>
  );
}

export default AlbumsPage;
