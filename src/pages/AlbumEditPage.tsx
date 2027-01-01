import { useCallback, useEffect, useState, type FormEvent } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import {
  createCollage,
  createGuest,
  createInvitation,
  createMemory,
  createMessage,
  deleteAlbum,
  deleteBouquetPhoto,
  deleteGuest,
  deleteMemory,
  deleteMessage,
  getAlbum,
  issueGuestInvitation,
  leaveAlbum,
  listGuests,
  listInvitations,
  listMembers,
  removeMember,
  reorderMemories,
  reorderMessages,
  revokeInvitation,
  updateAlbum,
  updateCollage,
  updateGuest,
  updateMemory,
  updateMessage,
} from "../api/albums";
import { errorMessage } from "../api/client";
import { describeError } from "../api/describeError";
import { MEMORY_PHOTO, preparePhoto } from "../api/photo";
import { roleLabels } from "../api/types";
import type {
  AlbumDetail,
  Guest,
  GuestCode,
  Invitation,
  IssuedInvitation,
  Member,
  Memory,
  MemoryInput,
  Message,
  MessageInput,
} from "../api/types";
import SiteHeader from "../components/SiteHeader";
import CollageForm from "../features/collage/CollageForm";

function move<T>(list: T[], index: number, delta: number): T[] {
  const next = [...list];
  const target = index + delta;
  if (target < 0 || target >= next.length) return list;
  [next[index], next[target]] = [next[target], next[index]];
  return next;
}

/** 表紙・はじめにの次から、思い出のページが始まる。 */
const FIRST_MEMORY_PAGE = 2;

const today = () => new Date().toISOString().slice(0, 10);

// ---- 思い出（写真とテキスト） ----

type MemoryFormProps = {
  initial?: Memory;
  submitLabel: string;
  onSubmit: (input: MemoryInput, photo: Blob | null) => Promise<void>;
  onCancel?: () => void;
};

function MemoryForm({ initial, submitLabel, onSubmit, onCancel }: MemoryFormProps) {
  const [input, setInput] = useState<MemoryInput>({
    title: initial?.title ?? "",
    date: initial?.date ?? today(),
    description: initial?.description ?? "",
    photoCaption: initial?.photoCaption ?? "",
  });
  const [file, setFile] = useState<File | null>(null);
  const [preview, setPreview] = useState(initial?.photoUrl ?? "");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!file) return;
    const url = URL.createObjectURL(file);
    setPreview(url);
    return () => URL.revokeObjectURL(url);
  }, [file]);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    if (!initial && !file) {
      setError("写真を選んでください。");
      return;
    }
    setSaving(true);
    try {
      await onSubmit(input, file ? await preparePhoto(file, MEMORY_PHOTO) : null);
      if (!initial) {
        setInput({ title: "", date: today(), description: "", photoCaption: "" });
        setFile(null);
        setPreview("");
      }
    } catch (err) {
      setError(describeError(err));
    } finally {
      setSaving(false);
    }
  };

  const set = (key: keyof MemoryInput) => (e: { target: { value: string } }) =>
    setInput((v) => ({ ...v, [key]: e.target.value }));

  return (
    <form className="form editor-form" onSubmit={submit}>
      <div className="editor-photo">
        {preview ? <img src={preview} alt="" /> : <span>写真を選択</span>}
        <label className="secondary-button small">
          {preview ? "写真を変更" : "写真を選ぶ"}
          <input
            type="file"
            accept="image/jpeg,image/png,image/webp"
            hidden
            onChange={(e) => {
              const selected = e.target.files?.[0];
              // 選択を残すと、同じ写真を選び直したときに change が起きないため、毎回空に戻す。
              e.target.value = "";
              if (selected) setFile(selected);
            }}
          />
        </label>
      </div>
      <div className="editor-fields">
        <label className="field">
          <span>タイトル</span>
          <input value={input.title} maxLength={100} required onChange={set("title")} />
        </label>
        <label className="field">
          <span>日付</span>
          <input type="date" value={input.date} required onChange={set("date")} />
        </label>
        <label className="field">
          <span>写真のキャプション（任意）</span>
          <input value={input.photoCaption} maxLength={200} onChange={set("photoCaption")} />
        </label>
        <label className="field">
          <span>本文（任意）</span>
          <textarea value={input.description} maxLength={1000} rows={3} onChange={set("description")} />
        </label>
        {error && <p className="form-error">{error}</p>}
        <div className="form-actions">
          <button type="submit" className="primary-button small" disabled={saving}>
            {saving ? "保存しています…" : submitLabel}
          </button>
          {onCancel && (
            <button type="button" className="text-button" onClick={onCancel}>
              キャンセル
            </button>
          )}
        </div>
      </div>
    </form>
  );
}

// ---- メッセージ ----

type MessageFormProps = {
  initial?: Message;
  guests: Guest[];
  submitLabel: string;
  onSubmit: (input: MessageInput) => Promise<void>;
  onCancel?: () => void;
};

function MessageForm({ initial, guests, submitLabel, onSubmit, onCancel }: MessageFormProps) {
  const empty: MessageInput = { senderName: "", recipientName: "", guestId: null, content: "", signature: "" };
  const [input, setInput] = useState<MessageInput>(
    initial
      ? {
          senderName: initial.senderName,
          recipientName: initial.guestId ? "" : initial.recipientName,
          guestId: initial.guestId,
          content: initial.content,
          signature: initial.signature,
        }
      : empty,
  );
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setSaving(true);
    try {
      await onSubmit(input);
      if (!initial) setInput(empty);
    } catch (err) {
      setError(describeError(err));
    } finally {
      setSaving(false);
    }
  };

  const set = (key: keyof MessageInput) => (e: { target: { value: string } }) =>
    setInput((v) => ({ ...v, [key]: e.target.value }));

  return (
    <form className="form" onSubmit={submit}>
      <div className="field-row">
        <label className="field">
          <span>宛先</span>
          <select
            value={input.guestId ?? ""}
            onChange={(e) => setInput((v) => ({ ...v, guestId: e.target.value || null }))}
          >
            {guests.map((g) => (
              <option key={g.id} value={g.id}>
                {g.name}（ゲスト）
              </option>
            ))}
            <option value="">宛先を入力する（全員に表示）</option>
          </select>
        </label>
        {!input.guestId && (
          <label className="field">
            <span>宛名</span>
            <input
              value={input.recipientName}
              maxLength={50}
              required
              placeholder="みんな"
              onChange={set("recipientName")}
            />
          </label>
        )}
        <label className="field">
          <span>差出人</span>
          <input value={input.senderName} maxLength={50} required onChange={set("senderName")} />
        </label>
      </div>
      <p className="muted small">
        {input.guestId
          ? "このメッセージは、宛先のゲストと、ホスト・ビュワーにだけ表示されます。"
          : "宛先をゲストにしないメッセージは、ゲストを含む全員に表示されます。"}
      </p>
      <label className="field">
        <span>本文</span>
        <textarea value={input.content} maxLength={2000} rows={4} required onChange={set("content")} />
      </label>
      {error && <p className="form-error">{error}</p>}
      <div className="form-actions">
        <button type="submit" className="primary-button small" disabled={saving}>
          {saving ? "保存しています…" : submitLabel}
        </button>
        {onCancel && (
          <button type="button" className="text-button" onClick={onCancel}>
            キャンセル
          </button>
        )}
      </div>
    </form>
  );
}

// ---- ページ本体 ----

function AlbumEditPage() {
  const { albumId = "" } = useParams();
  const navigate = useNavigate();
  const [detail, setDetail] = useState<AlbumDetail | null>(null);
  const [loadError, setLoadError] = useState("");
  const [notice, setNotice] = useState("");

  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [savingInfo, setSavingInfo] = useState(false);

  const [newPageKind, setNewPageKind] = useState<Memory["kind"]>("photo");
  const [editingMemory, setEditingMemory] = useState<string | null>(null);
  const [editingMessage, setEditingMessage] = useState<string | null>(null);

  const [invitations, setInvitations] = useState<Invitation[]>([]);
  const [issued, setIssued] = useState<IssuedInvitation | null>(null);
  const [expiresInDays, setExpiresInDays] = useState(7);
  const [inviteRole, setInviteRole] = useState<"viewer" | "host">("viewer");
  const [inviteName, setInviteName] = useState("");
  const [members, setMembers] = useState<Member[]>([]);
  const [guests, setGuests] = useState<Guest[]>([]);
  const [guestName, setGuestName] = useState("");
  const [guestCode, setGuestCode] = useState<{ guestId: string } & GuestCode | null>(null);
  const [now] = useState(() => Date.now());

  const load = useCallback(async () => {
    try {
      const d = await getAlbum(albumId);
      if (d.album.role !== "host") {
        navigate(`/albums/${albumId}`, { replace: true });
        return;
      }
      setDetail(d);
      setTitle(d.album.title);
      setDescription(d.album.description);
      const [inv, mem, gst] = await Promise.all([
        listInvitations(albumId),
        listMembers(albumId),
        listGuests(albumId),
      ]);
      setInvitations(inv);
      setMembers(mem);
      setGuests(gst);
    } catch (err) {
      setLoadError(errorMessage(err));
    }
  }, [albumId, navigate]);

  useEffect(() => {
    void load();
  }, [load]);

  const run = async (action: () => Promise<void>, done?: string) => {
    setNotice("");
    try {
      await action();
      if (done) setNotice(done);
    } catch (err) {
      setNotice(describeError(err));
    }
  };

  if (loadError) {
    return (
      <main className="app-page">
        <SiteHeader />
        <section className="panel narrow">
          <p className="form-error">{loadError}</p>
          <Link to="/albums" className="text-button">
            マイプロジェクトへ戻る
          </Link>
        </section>
      </main>
    );
  }
  if (!detail) {
    return <div className="page-loading">読み込み中…</div>;
  }

  const saveInfo = async (e: FormEvent) => {
    e.preventDefault();
    setSavingInfo(true);
    await run(async () => {
      const album = await updateAlbum(albumId, title.trim(), description.trim());
      setDetail((d) => (d ? { ...d, album } : d));
    }, "基本情報を保存しました。");
    setSavingInfo(false);
  };

  const setMemories = (memories: Memory[]) => setDetail((d) => (d ? { ...d, memories } : d));
  const setMessages = (messages: Message[]) => setDetail((d) => (d ? { ...d, messages } : d));

  const moveMemory = (index: number, delta: number) =>
    run(async () => {
      const next = move(detail.memories, index, delta);
      await reorderMemories(albumId, next.map((m) => m.id));
      setMemories(next);
    });

  const moveMessage = (index: number, delta: number) =>
    run(async () => {
      const next = move(detail.messages, index, delta);
      await reorderMessages(albumId, next.map((m) => m.id));
      setMessages(next);
    });

  const inviteUrl = issued ? `${window.location.origin}/join?code=${issued.code}` : "";

  const copy = (text: string) =>
    run(async () => {
      await navigator.clipboard.writeText(text);
    }, "コピーしました。");

  return (
    <main className="app-page">
      <SiteHeader />

      <section className="editor">
        <div className="editor-heading">
          <p className="eyebrow">EDIT PROJECT</p>
          <h1 className="page-title">{detail.album.title}</h1>
          <div className="album-toolbar">
            <Link to="/albums" className="text-button">
              ← マイプロジェクト
            </Link>
            <Link to={`/albums/${albumId}`} className="secondary-button small">
              アルバムを見る
            </Link>
          </div>
          {notice && <p className="album-notice">{notice}</p>}
        </div>

        {/* 基本情報 */}
        <form className="panel form" onSubmit={saveInfo}>
          <h2 className="panel-title">基本情報</h2>
          <label className="field">
            <span>タイトル（表紙に表示されます）</span>
            <input value={title} maxLength={100} required onChange={(e) => setTitle(e.target.value)} />
          </label>
          <label className="field">
            <span>ひとこと（はじめのページに表示されます）</span>
            <textarea value={description} maxLength={500} rows={3} onChange={(e) => setDescription(e.target.value)} />
          </label>
          <div className="form-actions">
            <button type="submit" className="primary-button small" disabled={savingInfo || !title.trim()}>
              保存する
            </button>
          </div>
        </form>

        {/* 思い出のページ */}
        <section className="panel">
          <h2 className="panel-title">思い出のページ（写真とテキスト）</h2>
          <ul className="editor-list">
            {detail.memories.map((memory, index) => (
              <li key={memory.id} className="editor-item">
                {editingMemory === memory.id && memory.kind === "collage" ? (
                  <CollageForm
                    initial={memory}
                    today={today()}
                    pageNumber={FIRST_MEMORY_PAGE + index}
                    submitLabel="保存する"
                    onCancel={() => setEditingMemory(null)}
                    onSubmit={async (input) => {
                      const updated = await updateCollage(albumId, memory.id, input);
                      setMemories(detail.memories.map((m) => (m.id === memory.id ? updated : m)));
                      setEditingMemory(null);
                    }}
                  />
                ) : editingMemory === memory.id ? (
                  <MemoryForm
                    initial={memory}
                    submitLabel="保存する"
                    onCancel={() => setEditingMemory(null)}
                    onSubmit={async (input, photo) => {
                      const updated = await updateMemory(albumId, memory.id, input, photo);
                      setMemories(detail.memories.map((m) => (m.id === memory.id ? updated : m)));
                      setEditingMemory(null);
                    }}
                  />
                ) : (
                  <div className="editor-summary">
                    <img src={memory.photos[0]?.photoUrl ?? memory.photoUrl} alt="" loading="lazy" />
                    <div>
                      <strong>{memory.title}</strong>
                      {memory.kind === "collage" && (
                        <span className="role-badge">コラージュ {memory.photos.length}枚</span>
                      )}
                      <span className="muted small">{memory.date.replaceAll("-", ".")}</span>
                    </div>
                    <div className="editor-item-actions">
                      <button type="button" className="icon-button" aria-label="上へ" disabled={index === 0} onClick={() => moveMemory(index, -1)}>
                        ↑
                      </button>
                      <button
                        type="button"
                        className="icon-button"
                        aria-label="下へ"
                        disabled={index === detail.memories.length - 1}
                        onClick={() => moveMemory(index, 1)}
                      >
                        ↓
                      </button>
                      <button type="button" className="text-button" onClick={() => setEditingMemory(memory.id)}>
                        編集
                      </button>
                      <button
                        type="button"
                        className="text-button danger"
                        onClick={() => {
                          if (!window.confirm(`「${memory.title}」を削除しますか？`)) return;
                          void run(async () => {
                            await deleteMemory(albumId, memory.id);
                            setMemories(detail.memories.filter((m) => m.id !== memory.id));
                          });
                        }}
                      >
                        削除
                      </button>
                    </div>
                  </div>
                )}
              </li>
            ))}
          </ul>
          <h3 className="sub-title">ページを追加</h3>
          <div className="page-kinds" role="group" aria-label="ページの種類">
            <button type="button" aria-pressed={newPageKind === "photo"} onClick={() => setNewPageKind("photo")}>
              写真1枚
            </button>
            <button type="button" aria-pressed={newPageKind === "collage"} onClick={() => setNewPageKind("collage")}>
              コラージュ
            </button>
          </div>
          {/* 切り替えても入力中の内容が消えないよう、両方を残して片方だけ表示する。 */}
          <div hidden={newPageKind !== "photo"}>
            <MemoryForm
              submitLabel="追加する"
              onSubmit={async (input, photo) => {
                const created = await createMemory(albumId, input, photo!);
                setMemories([...detail.memories, created]);
              }}
            />
          </div>
          <div hidden={newPageKind !== "collage"}>
            <CollageForm
              today={today()}
              pageNumber={FIRST_MEMORY_PAGE + detail.memories.length}
              submitLabel="追加する"
              onSubmit={async (input) => {
                const created = await createCollage(albumId, input);
                setMemories([...detail.memories, created]);
              }}
            />
          </div>
        </section>

        {/* メッセージ */}
        <section className="panel">
          <h2 className="panel-title">メッセージのページ</h2>
          <ul className="editor-list">
            {detail.messages.map((message, index) => (
              <li key={message.id} className="editor-item">
                {editingMessage === message.id ? (
                  <MessageForm
                    initial={message}
                    guests={guests}
                    submitLabel="保存する"
                    onCancel={() => setEditingMessage(null)}
                    onSubmit={async (input) => {
                      const updated = await updateMessage(albumId, message.id, input);
                      setMessages(detail.messages.map((m) => (m.id === message.id ? updated : m)));
                      setEditingMessage(null);
                    }}
                  />
                ) : (
                  <div className="editor-summary">
                    <div>
                      <strong>
                        {message.recipientName} へ（{message.senderName} より）
                      </strong>
                      {message.guestId && <span className="role-badge guest">ゲスト宛て</span>}
                      <span className="muted small clamp">{message.content}</span>
                    </div>
                    <div className="editor-item-actions">
                      <button type="button" className="icon-button" aria-label="上へ" disabled={index === 0} onClick={() => moveMessage(index, -1)}>
                        ↑
                      </button>
                      <button
                        type="button"
                        className="icon-button"
                        aria-label="下へ"
                        disabled={index === detail.messages.length - 1}
                        onClick={() => moveMessage(index, 1)}
                      >
                        ↓
                      </button>
                      <button type="button" className="text-button" onClick={() => setEditingMessage(message.id)}>
                        編集
                      </button>
                      <button
                        type="button"
                        className="text-button danger"
                        onClick={() => {
                          if (!window.confirm("このメッセージを削除しますか？")) return;
                          void run(async () => {
                            await deleteMessage(albumId, message.id);
                            setMessages(detail.messages.filter((m) => m.id !== message.id));
                          });
                        }}
                      >
                        削除
                      </button>
                    </div>
                  </div>
                )}
              </li>
            ))}
          </ul>
          <h3 className="sub-title">メッセージを追加</h3>
          <MessageForm
            guests={guests}
            submitLabel="追加する"
            onSubmit={async (input) => {
              const created = await createMessage(albumId, input);
              setMessages([...detail.messages, created]);
            }}
          />
        </section>

        {/* 花束の写真 */}
        {detail.bouquet.length > 0 && (
          <section className="panel bouquet-manage">
            <h2 className="panel-title">花束の写真（{detail.bouquet.length}枚）</h2>
            <ul>
              {detail.bouquet.map((p) => (
                <li key={p.id}>
                  <img src={p.photoUrl} alt={`${p.uploadedBy.username}さんの写真`} loading="lazy" />
                  <span>{p.uploadedBy.username}</span>
                  <button
                    type="button"
                    className="text-button"
                    onClick={() => {
                      if (!window.confirm("この写真を花束から外しますか？")) return;
                      void run(async () => {
                        await deleteBouquetPhoto(albumId, p.id);
                        setDetail((d) => (d ? { ...d, bouquet: d.bouquet.filter((x) => x.id !== p.id) } : d));
                      });
                    }}
                  >
                    外す
                  </button>
                </li>
              ))}
            </ul>
          </section>
        )}

        {/* ゲスト */}
        <section className="panel">
          <h2 className="panel-title">ゲスト（メッセージを贈る相手）</h2>
          <p className="muted small">
            ゲストを登録すると、メッセージの宛先に選べます。ゲストには専用の招待コードを渡してください。そのコードで参加した人には、自分宛てのメッセージと宛先なしのメッセージだけが表示されます。
          </p>
          {guests.length > 0 && (
            <ul className="simple-list">
              {guests.map((g) => {
                const count = detail.messages.filter((m) => m.guestId === g.id).length;
                const code = guestCode?.guestId === g.id ? guestCode : null;
                const codeUrl = code ? `${window.location.origin}/join?code=${code.code}` : "";
                return (
                  <li key={g.id} className="guest-item">
                    <div className="guest-row">
                      <strong>{g.name}</strong>
                      <span className="muted small">メッセージ {count}通</span>
                      <span className={`status-badge ${g.joinedUsername ? "active" : ""}`}>
                        {g.joinedUsername ? `${g.joinedUsername} さんが参加済み` : "未参加"}
                      </span>
                    </div>
                    <div className="form-actions">
                      <button
                        type="button"
                        className="secondary-button small"
                        onClick={() =>
                          run(async () => {
                            const issued = await issueGuestInvitation(albumId, g.id, 30);
                            setGuestCode({ guestId: g.id, ...issued });
                            setGuests((list) =>
                              list.map((x) => (x.id === g.id ? { ...x, codeExpiresAt: issued.expiresAt } : x)),
                            );
                          })
                        }
                      >
                        {g.codeExpiresAt ? "招待コードを発行し直す" : "招待コードを発行"}
                      </button>
                      <button
                        type="button"
                        className="text-button"
                        onClick={() => {
                          const name = window.prompt("ゲストの名前", g.name)?.trim();
                          if (!name || name === g.name) return;
                          void run(async () => {
                            const updated = await updateGuest(albumId, g.id, name);
                            setGuests((list) => list.map((x) => (x.id === g.id ? updated : x)));
                            setMessages(
                              detail.messages.map((m) => (m.guestId === g.id ? { ...m, recipientName: name } : m)),
                            );
                          });
                        }}
                      >
                        名前を変更
                      </button>
                      <button
                        type="button"
                        className="text-button danger"
                        onClick={() => {
                          if (count > 0) {
                            setNotice(`${g.name} さん宛てのメッセージがあるため削除できません。先に宛先を変更してください。`);
                            return;
                          }
                          if (!window.confirm(`ゲスト「${g.name}」を削除しますか？`)) return;
                          void run(async () => {
                            await deleteGuest(albumId, g.id);
                            setGuests((list) => list.filter((x) => x.id !== g.id));
                            setMembers(await listMembers(albumId));
                          });
                        }}
                      >
                        削除
                      </button>
                    </div>
                    {code && (
                      <div className="invite-issued">
                        <span className="invite-code">{code.code}</span>
                        <div className="form-actions">
                          <button type="button" className="secondary-button small" onClick={() => copy(code.code)}>
                            コードをコピー
                          </button>
                          <button type="button" className="secondary-button small" onClick={() => copy(codeUrl)}>
                            招待リンクをコピー
                          </button>
                        </div>
                        <span className="muted small">
                          {g.name} さん専用です。{new Date(code.expiresAt).toLocaleString("ja-JP")} まで有効
                        </span>
                      </div>
                    )}
                    {!code && g.codeExpiresAt && (
                      <span className="muted small">
                        招待コード発行済み（{new Date(g.codeExpiresAt).toLocaleDateString("ja-JP")} まで有効）
                      </span>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
          <form
            className="form-actions"
            onSubmit={(e) => {
              e.preventDefault();
              const name = guestName.trim();
              if (!name) return;
              void run(async () => {
                const created = await createGuest(albumId, name);
                setGuests((list) => [...list, created]);
                setGuestName("");
              });
            }}
          >
            <label className="field inline">
              <span>名前</span>
              <input value={guestName} maxLength={50} placeholder="例：佐藤先生" onChange={(e) => setGuestName(e.target.value)} />
            </label>
            <button type="submit" className="primary-button small" disabled={!guestName.trim()}>
              ゲストを追加
            </button>
          </form>
        </section>

        {/* 招待コード */}
        <section className="panel">
          <h2 className="panel-title">招待コード（ビュワー・ホスト）</h2>
          <p className="muted small">
            ビュワー用のコードは、何人でも同じコードで参加できます（名前は参加時に各自で決めます）。ホスト用は名前を決めて発行する特別なコードで、1人だけが使え、参加した人はあなたと同じように編集・招待ができます。ゲストには上の欄から専用のコードを発行してください。コードは発行時にのみ表示されます。
          </p>
          <div className="form-actions">
            <label className="field inline">
              <span>参加する人</span>
              <select value={inviteRole} onChange={(e) => setInviteRole(e.target.value as "viewer" | "host")}>
                <option value="viewer">ビュワー</option>
                <option value="host">ホスト</option>
              </select>
            </label>
            {inviteRole === "host" && (
              <label className="field inline">
                <span>名前</span>
                <input
                  value={inviteName}
                  maxLength={50}
                  placeholder="例：田中さん"
                  onChange={(e) => setInviteName(e.target.value)}
                />
              </label>
            )}
            <label className="field inline">
              <span>有効期限</span>
              <select value={expiresInDays} onChange={(e) => setExpiresInDays(Number(e.target.value))}>
                <option value={1}>1日</option>
                <option value={7}>7日</option>
                <option value={14}>14日</option>
                <option value={30}>30日</option>
              </select>
            </label>
            <button
              type="button"
              className="primary-button small"
              disabled={inviteRole === "host" && !inviteName.trim()}
              onClick={() =>
                run(async () => {
                  const inv = await createInvitation(albumId, expiresInDays, inviteRole, inviteName.trim());
                  setInviteName("");
                  setIssued(inv);
                  setInvitations((list) => [inv, ...list]);
                })
              }
            >
              招待コードを発行
            </button>
          </div>
          {issued && (
            <div className="invite-issued">
              <span className="invite-code">{issued.code}</span>
              <span className="muted small">
                {issued.role === "host" ? `${issued.name} さん専用のホスト用招待コード` : "ビュワー用の招待コード"}
              </span>
              <div className="form-actions">
                <button type="button" className="secondary-button small" onClick={() => copy(issued.code)}>
                  コードをコピー
                </button>
                <button type="button" className="secondary-button small" onClick={() => copy(inviteUrl)}>
                  招待リンクをコピー
                </button>
              </div>
              <span className="muted small">
                {new Date(issued.expiresAt).toLocaleString("ja-JP")} まで有効
              </span>
            </div>
          )}
          {invitations.length > 0 && (
            <ul className="simple-list">
              {invitations.map((inv) => {
                const expired = new Date(inv.expiresAt).getTime() < now;
                const state = inv.revokedAt ? "無効" : inv.usedAt ? "使用済み" : expired ? "期限切れ" : "有効";
                return (
                  <li key={inv.id}>
                    <span>
                      {inv.role === "host" ? `ホスト用（${inv.name}）` : "ビュワー用"} · {new Date(inv.createdAt).toLocaleDateString("ja-JP")} 発行 ·{" "}
                      {new Date(inv.expiresAt).toLocaleDateString("ja-JP")} まで
                    </span>
                    <span className={`status-badge ${state === "有効" ? "active" : ""}`}>{state}</span>
                    {state === "有効" && (
                      <button
                        type="button"
                        className="text-button danger"
                        onClick={() =>
                          run(async () => {
                            await revokeInvitation(albumId, inv.id);
                            setInvitations((list) =>
                              list.map((i) => (i.id === inv.id ? { ...i, revokedAt: new Date().toISOString() } : i)),
                            );
                            if (issued?.id === inv.id) setIssued(null);
                          }, "招待コードを無効にしました。")
                        }
                      >
                        無効にする
                      </button>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </section>

        {/* 参加者 */}
        <section className="panel">
          <h2 className="panel-title">参加者（{members.length}人）</h2>
          <ul className="simple-list">
            {members.map((m) => (
              <li key={m.id}>
                <span>
                  {m.username}
                  {m.accountName !== m.username && <span className="muted small">（{m.accountName}）</span>}
                </span>
                <span className={`role-badge ${m.role}`}>{roleLabels[m.role]}</span>
                {m.role !== "host" && (
                  <button
                    type="button"
                    className="text-button danger"
                    onClick={() => {
                      if (!window.confirm(`${m.username} さんをプロジェクトから外しますか？`)) return;
                      void run(async () => {
                        await removeMember(albumId, m.id);
                        setMembers((list) => list.filter((x) => x.id !== m.id));
                        if (m.role === "guest") setGuests(await listGuests(albumId));
                      });
                    }}
                  >
                    外す
                  </button>
                )}
              </li>
            ))}
          </ul>
        </section>

        {/* 削除 */}
        <section className="panel danger-zone">
          <h2 className="panel-title">プロジェクトの削除</h2>
          <p className="muted small">
            写真・メッセージ・花束を含むすべてのデータが削除され、元に戻せません。参加者も閲覧できなくなります。
          </p>
          <button
            type="button"
            className="danger-button"
            onClick={() => {
              const answer = window.prompt(`削除するには、プロジェクト名「${detail.album.title}」を入力してください。`);
              if (answer !== detail.album.title) return;
              void run(async () => {
                await deleteAlbum(albumId);
                navigate("/albums", { replace: true });
              });
            }}
          >
            プロジェクトを削除
          </button>
          {members.filter((m) => m.role === "host").length > 1 && (
            <p className="muted small">
              ほかにもホストがいるので、プロジェクトを残したまま
              <button
                type="button"
                className="text-button"
                onClick={() => {
                  if (!window.confirm("ホストをやめてこのプロジェクトから退出しますか？")) return;
                  void run(async () => {
                    await leaveAlbum(albumId);
                    navigate("/albums", { replace: true });
                  });
                }}
              >
                退出する
              </button>
              こともできます。
            </p>
          )}
        </section>
      </section>
    </main>
  );
}

export default AlbumEditPage;
