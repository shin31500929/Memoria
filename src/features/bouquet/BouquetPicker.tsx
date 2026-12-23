import { useEffect, useRef } from "react";
import type { BouquetPhoto } from "../../api/types";

type BouquetPickerProps = {
  /** 自分が花束に追加した画像。 */
  photos: BouquetPhoto[];
  /** あと何枚追加できるか。 */
  remaining: number;
  /** 処理中の表示（例：「追加しています… 3/8」）。処理中でなければ空。 */
  busy: string;
  /** 直前の操作の結果。 */
  notice: string;
  onAdd: (files: File[]) => void;
  onReplace: (photoId: string, file: File) => void;
  onRemove: (photoId: string) => void;
  onClose: () => void;
};

const ACCEPT = "image/jpeg,image/png,image/webp";

/** 花束に入れる自分の画像を選ぶ画面。追加した画像は、あとから別の画像に変更したり外したりできる。 */
function BouquetPicker({ photos, remaining, busy, notice, onAdd, onReplace, onRemove, onClose }: BouquetPickerProps) {
  const closeRef = useRef<HTMLButtonElement>(null);
  const addRef = useRef<HTMLInputElement>(null);
  const replaceRef = useRef<HTMLInputElement>(null);
  const replacingId = useRef("");

  useEffect(() => {
    closeRef.current?.focus();
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  return (
    <div className="message-dialog-backdrop" onClick={onClose}>
      <div
        className="message-dialog bouquet-picker"
        role="dialog"
        aria-modal="true"
        aria-label="花束の画像を選択"
        onClick={(e) => e.stopPropagation()}
      >
        <button ref={closeRef} type="button" className="message-dialog-close" aria-label="閉じる" onClick={onClose}>
          ×
        </button>
        <h2>花束の画像を選択</h2>
        <p className="muted small">
          {photos.length > 0
            ? "あなたが花束に入れた画像です。あとから変更したり、外したりできます。"
            : "花束に入れる画像を選んでください。あとから変更できます。"}
        </p>

        <p className="muted small bouquet-picker-notice" role="status">
          {notice}
        </p>

        {photos.length > 0 && (
          <ul className="bouquet-picker-list">
            {photos.map((p, i) => (
              <li key={p.id}>
                <img src={p.photoUrl} alt={`あなたの画像 ${i + 1}`} />
                <div>
                  <button
                    type="button"
                    className="text-button"
                    disabled={busy !== ""}
                    onClick={() => {
                      replacingId.current = p.id;
                      replaceRef.current?.click();
                    }}
                  >
                    変更
                  </button>
                  <button type="button" className="text-button danger" disabled={busy !== ""} onClick={() => onRemove(p.id)}>
                    外す
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}

        <button
          type="button"
          className="primary-button small"
          disabled={busy !== "" || remaining <= 0}
          onClick={() => addRef.current?.click()}
        >
          {busy || (remaining > 0 ? `画像を選ぶ（あと${remaining}枚）` : "これ以上追加できません")}
        </button>

        <input
          ref={addRef}
          type="file"
          accept={ACCEPT}
          multiple
          hidden
          data-testid="bouquet-add"
          onChange={(e) => {
            const files = Array.from(e.target.files ?? []);
            e.target.value = "";
            if (files.length > 0) onAdd(files);
          }}
        />
        <input
          ref={replaceRef}
          type="file"
          accept={ACCEPT}
          hidden
          data-testid="bouquet-replace"
          onChange={(e) => {
            const file = e.target.files?.[0];
            e.target.value = "";
            if (file) onReplace(replacingId.current, file);
          }}
        />
      </div>
    </div>
  );
}

export default BouquetPicker;
