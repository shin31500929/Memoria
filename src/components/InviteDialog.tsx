import { useEffect, useRef, useState, type FormEvent } from "react";
import { setDisplayName } from "../api/albums";
import { errorMessage } from "../api/client";
import { roleLabels, type Album } from "../api/types";

type InviteDialogProps = {
  album: Album;
  /** 最初に表示する内容。confirm: 閲覧するかの確認 / name: 名前の設定 */
  initialStep: "confirm" | "name";
  onOpen: () => void;
  onClose: () => void;
};

/**
 * 招待されたプロジェクトをマイプロジェクトに追加したあと、すぐに閲覧するかを確認する。
 * はじめて参加する人は、閲覧する前にプロジェクト内の名前を設定する。
 */
function InviteDialog({ album, initialStep, onOpen, onClose }: InviteDialogProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const [step, setStep] = useState(initialStep);
  const [name, setName] = useState(album.displayName);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    const dialog = ref.current;
    dialog?.showModal();
    return () => dialog?.close();
  }, []);

  const join = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setSaving(true);
    try {
      await setDisplayName(album.id, name.trim());
      onOpen();
    } catch (err) {
      setError(errorMessage(err));
      setSaving(false);
    }
  };

  return (
    <dialog
      ref={ref}
      className="invite-dialog"
      aria-labelledby="invite-dialog-title"
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
    >
      <p className="eyebrow">YOU ARE INVITED</p>
      <h2 id="invite-dialog-title">{album.title}</h2>
      {step === "confirm" ? (
        <>
          <p className="muted">
            {album.nameConfirmed ? (
              <>
                このプロジェクトはマイプロジェクトに入っています。
                <br />
                {roleLabels[album.role]}として参加しています。
              </>
            ) : (
              <>
                マイプロジェクトに追加しました。
                <br />
                {album.hostName} さんから、{roleLabels[album.role]}として招待されています。
              </>
            )}
          </p>
          <p className="invite-dialog-question">閲覧しますか？</p>
          <div className="invite-dialog-actions">
            <button
              type="button"
              className="primary-button"
              autoFocus
              onClick={() => (album.nameConfirmed ? onOpen() : setStep("name"))}
            >
              はい
            </button>
            <button type="button" className="secondary-button" onClick={onClose}>
              戻る
            </button>
          </div>
        </>
      ) : (
        <form className="form" onSubmit={join}>
          <p className="muted">はじめての参加です。このプロジェクトで使う名前を設定してください。</p>
          <label className="field">
            <span>プロジェクト内の名前</span>
            <input value={name} maxLength={50} required autoFocus onChange={(e) => setName(e.target.value)} />
          </label>
          {error && <p className="form-error">{error}</p>}
          <div className="invite-dialog-actions">
            <button type="submit" className="primary-button" disabled={saving || !name.trim()}>
              {saving ? "参加しています…" : "参加する"}
            </button>
            <button type="button" className="secondary-button" onClick={onClose}>
              戻る
            </button>
          </div>
        </form>
      )}
    </dialog>
  );
}

export default InviteDialog;
