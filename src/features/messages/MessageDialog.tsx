import { useEffect, useRef } from "react";
import type { Message } from "../../api/types";

type MessageDialogProps = {
  message: Message;
  onClose: () => void;
};

/** カードを選んだときに開く、その人からのメッセージ。 */
function MessageDialog({ message, onClose }: MessageDialogProps) {
  const closeRef = useRef<HTMLButtonElement>(null);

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
        className="message-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="message-dialog-title"
        onClick={(e) => e.stopPropagation()}
      >
        <button ref={closeRef} type="button" className="message-dialog-close" aria-label="閉じる" onClick={onClose}>
          ×
        </button>

        <span className="section-label">A LETTER FROM</span>
        <h2 id="message-dialog-title">{message.senderName}</h2>

        <div className="letter">
          <span className="letter-recipient">TO {message.recipientName.toUpperCase()},</span>
          <p className="letter-content">{message.content}</p>
          {message.signature && <p className="letter-sign">{message.signature}</p>}
          <span className="message-sender">FROM {message.senderName.toUpperCase()}</span>
        </div>
      </div>
    </div>
  );
}

export default MessageDialog;
