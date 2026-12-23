import { useEffect, useRef } from "react";
import { roleLabels, type Album } from "../api/types";

type InviteDialogProps = {
  album: Album;
  alreadyMember: boolean;
  onOpen: () => void;
  onClose: () => void;
};

/** 招待されたプロジェクトをマイプロジェクトに追加したあと、すぐに閲覧するかを確認する。 */
function InviteDialog({ album, alreadyMember, onOpen, onClose }: InviteDialogProps) {
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = ref.current;
    dialog?.showModal();
    return () => dialog?.close();
  }, []);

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
      <p className="muted">
        {alreadyMember ? "このプロジェクトはマイプロジェクトに入っています。" : "マイプロジェクトに追加しました。"}
        <br />
        {album.hostName} さんのプロジェクトに、{roleLabels[album.role]}として参加しています。
      </p>
      <p className="invite-dialog-question">閲覧しますか？</p>
      <div className="invite-dialog-actions">
        <button type="button" className="primary-button" autoFocus onClick={onOpen}>
          はい
        </button>
        <button type="button" className="secondary-button" onClick={onClose}>
          戻る
        </button>
      </div>
    </dialog>
  );
}

export default InviteDialog;
