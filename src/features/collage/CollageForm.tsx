import { useEffect, useRef, useState, type FormEvent } from "react";
import "../../pages/AlbumPage.css";
import { describeError } from "../../api/describeError";
import { COLLAGE_PHOTO, preparePhoto } from "../../api/photo";
import type { CollageInput, CollageLayout, Memory } from "../../api/types";
import CollagePage from "./CollagePage";
import { MAX_COLLAGE_PHOTOS, MIN_COLLAGE_PHOTOS } from "./collageLayout";

const layouts: { value: CollageLayout; label: string }[] = [
  { value: "grid", label: "きれいに並べる" },
  { value: "feature", label: "1枚を大きく" },
  { value: "scatter", label: "散りばめる" },
];

/** 並べる写真。photo があれば新しく選んだ写真、なければ保存済みの写真（id はその ID）。 */
type Item = { id: string; url: string; photo?: Blob };

type CollageFormProps = {
  initial?: Memory;
  today: string;
  pageNumber: number;
  submitLabel: string;
  onSubmit: (input: CollageInput) => Promise<void>;
  onCancel?: () => void;
};

function CollageForm({ initial, today, pageNumber, submitLabel, onSubmit, onCancel }: CollageFormProps) {
  const empty = { title: "", date: today, description: "" };
  const [text, setText] = useState(
    initial ? { title: initial.title, date: initial.date, description: initial.description } : empty,
  );
  const [layout, setLayout] = useState<CollageLayout>(initial?.layout || "grid");
  const [items, setItems] = useState<Item[]>(
    () => initial?.photos.map((p) => ({ id: p.id, url: p.photoUrl })) ?? [],
  );
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);

  // 新しく選んだ写真のプレビュー用 URL は、画面を閉じるときにまとめて解放する。
  const urlsRef = useRef<string[]>([]);
  const nextIdRef = useRef(0);
  const releaseUrls = () => {
    urlsRef.current.forEach((url) => URL.revokeObjectURL(url));
    urlsRef.current = [];
  };
  useEffect(() => releaseUrls, []);

  /** 選んだ写真を縮小して末尾に加える。読み込めない写真や上限を超えた分は加えずに知らせる。 */
  const addFiles = async (files: File[]) => {
    const targets = files.slice(0, MAX_COLLAGE_PHOTOS - items.length);
    setError("");
    setLoading(true);
    const added: Item[] = [];
    const problems: string[] = [];
    for (const file of targets) {
      try {
        const photo = await preparePhoto(file, COLLAGE_PHOTO);
        const url = URL.createObjectURL(photo);
        urlsRef.current.push(url);
        added.push({ id: `new-${nextIdRef.current++}`, url, photo });
      } catch (err) {
        problems.push(`${file.name}：${describeError(err)}`);
      }
    }
    if (files.length > targets.length) {
      problems.push(`写真は${MAX_COLLAGE_PHOTOS}枚までなので、${files.length - targets.length}枚は追加しませんでした。`);
    }
    setItems((list) => [...list, ...added]);
    setError(problems.join("\n"));
    setLoading(false);
  };

  const swap = (index: number, target: number) =>
    setItems((list) => {
      const next = [...list];
      [next[index], next[target]] = [next[target], next[index]];
      return next;
    });

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    if (items.length < MIN_COLLAGE_PHOTOS) {
      setError(`写真を${MIN_COLLAGE_PHOTOS}枚以上選んでください。`);
      return;
    }
    setSaving(true);
    try {
      await onSubmit({ ...text, layout, photos: items.map((item) => item.photo ?? item.id) });
      if (!initial) {
        setText(empty);
        setItems([]);
        releaseUrls();
      }
    } catch (err) {
      setError(describeError(err));
    } finally {
      setSaving(false);
    }
  };

  const set = (key: keyof typeof text) => (e: { target: { value: string } }) =>
    setText((v) => ({ ...v, [key]: e.target.value }));
  const busy = loading || saving;

  return (
    <form className="form editor-form collage-form" onSubmit={submit}>
      <div className="collage-preview">
        <div className="album-leaf" aria-hidden="true">
          {items.length > 0 ? (
            <CollagePage
              title={text.title || "タイトル"}
              date={text.date}
              description={text.description}
              layout={layout}
              photoUrls={items.map((item) => item.url)}
              pageNumber={pageNumber}
            />
          ) : (
            <span className="collage-preview-empty">写真を選ぶと、ここに仕上がりが表示されます</span>
          )}
        </div>
      </div>

      <div className="editor-fields">
        <fieldset className="collage-layouts">
          <legend>並べ方</legend>
          {layouts.map((option) => (
            <label key={option.value}>
              <input
                type="radio"
                name={`layout-${initial?.id ?? "new"}`}
                checked={layout === option.value}
                onChange={() => setLayout(option.value)}
              />
              <span>{option.label}</span>
            </label>
          ))}
        </fieldset>

        <div className="field">
          <span>
            写真（{MIN_COLLAGE_PHOTOS}〜{MAX_COLLAGE_PHOTOS}枚・{items.length}枚選択中）
          </span>
          {items.length > 0 && (
            <ol className="collage-photos">
              {items.map((item, index) => (
                <li key={item.id}>
                  <img src={item.url} alt={`${index + 1}枚目の写真`} />
                  <div>
                    <button
                      type="button"
                      className="icon-button"
                      aria-label={`${index + 1}枚目を前へ`}
                      disabled={busy || index === 0}
                      onClick={() => swap(index, index - 1)}
                    >
                      ←
                    </button>
                    <button
                      type="button"
                      className="icon-button"
                      aria-label={`${index + 1}枚目を外す`}
                      disabled={busy}
                      onClick={() => setItems((list) => list.filter((x) => x.id !== item.id))}
                    >
                      ×
                    </button>
                    <button
                      type="button"
                      className="icon-button"
                      aria-label={`${index + 1}枚目を後ろへ`}
                      disabled={busy || index === items.length - 1}
                      onClick={() => swap(index, index + 1)}
                    >
                      →
                    </button>
                  </div>
                </li>
              ))}
            </ol>
          )}
          {items.length < MAX_COLLAGE_PHOTOS && (
            <label className="secondary-button small collage-add">
              {loading ? "読み込んでいます…" : "写真を追加（複数選べます）"}
              <input
                type="file"
                accept="image/jpeg,image/png,image/webp"
                multiple
                hidden
                disabled={busy}
                onChange={(e) => {
                  const files = Array.from(e.target.files ?? []);
                  // 選択を残すと、同じ写真を選び直したときに change が起きないため、毎回空に戻す。
                  e.target.value = "";
                  if (files.length > 0) void addFiles(files);
                }}
              />
            </label>
          )}
        </div>

        <label className="field">
          <span>タイトル</span>
          <input value={text.title} maxLength={100} required onChange={set("title")} />
        </label>
        <label className="field">
          <span>日付</span>
          <input type="date" value={text.date} required onChange={set("date")} />
        </label>
        <label className="field">
          <span>本文（任意）</span>
          <textarea value={text.description} maxLength={1000} rows={3} onChange={set("description")} />
        </label>
        {error && <p className="form-error">{error}</p>}
        <div className="form-actions">
          <button type="submit" className="primary-button small" disabled={busy}>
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

export default CollageForm;
