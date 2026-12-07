
import type { Message } from '../../types/message'

type MessagePageProps = {
  message: Message
  pageNumber: number
}

function MessagePage({ message, pageNumber }: MessagePageProps) {
  return (
    <div className="album-leaf-inner messages-content">
      <span className="page-number">
        {String(pageNumber).padStart(2, '0')}
      </span>

      <span className="section-label">
        WORDS FROM EVERYONE
      </span>

      <h2>{message.to}</h2>

      <div className="letter">
        <span>DEAR YOU,</span>

        <p>{message.content}</p>

        <p className="letter-sign">
          {message.signature}
        </p>

        <span className="message-sender">
          FROM {message.from}
        </span>
      </div>
    </div>
  )
}

export default MessagePage
