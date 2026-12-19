import type { Message } from "../../api/types";
import { EnvelopeMark } from "../../components/Marks";

/** 1ページに並べるメッセージカードの枚数。 */
export const MESSAGE_CARDS_PER_PAGE = 8;

type MessageCardsPageProps = {
  messages: Message[];
  pageNumber: number;
  onOpen: (message: Message) => void;
};

/** メッセージのページ：書いた人の名前が入ったカードを 2列×4段で並べる。カードを選ぶとメッセージが開く。 */
function MessageCardsPage({ messages, pageNumber, onOpen }: MessageCardsPageProps) {
  return (
    <div className="album-leaf-inner messages-content">
      <span className="page-number">{String(pageNumber).padStart(2, "0")}</span>

      <span className="section-label">WORDS FROM EVERYONE</span>

      <ul className="message-cards">
        {messages.map((message) => (
          <li key={message.id}>
            <button
              type="button"
              className="message-card"
              onClick={() => onOpen(message)}
              aria-label={`${message.senderName}さんからのメッセージを開く`}
            >
              <span className="message-card-label">A LETTER FROM</span>
              <span className="message-card-name">{message.senderName}</span>
              <span className="message-card-seal" aria-hidden="true">
                <EnvelopeMark />
              </span>
            </button>
          </li>
        ))}
      </ul>

      <span className="page-footer">TAP A CARD TO READ</span>
    </div>
  );
}

export default MessageCardsPage;
