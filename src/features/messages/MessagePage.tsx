import type { Message } from "../../api/types";

type MessagePageProps = {
  message: Message;
  pageNumber: number;
};

function MessagePage({ message, pageNumber }: MessagePageProps) {
  return (
    <div className="album-leaf-inner messages-content">
      <span className="page-number">{String(pageNumber).padStart(2, "0")}</span>

      <span className="section-label">WORDS FROM EVERYONE</span>

      <h2>{message.recipientName}</h2>

      <div className="letter">
        <span className="letter-recipient">{message.recipientName.toUpperCase()},</span>

        <p className="letter-content">{message.content}</p>

        {message.signature && <p className="letter-sign">{message.signature}</p>}

        <span className="message-sender">FROM {message.senderName.toUpperCase()}</span>
      </div>
    </div>
  );
}

export default MessagePage;
