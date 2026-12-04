import type { Message } from '../../types/message'

//Propsの型定義
type MessagePageProps = {
  message: Message
  pageNumber: number
}

//コンポーネントの定義
function MessagePage({ message, pageNumber }: MessagePageProps) {//分割代入
  return (
    <div className="album-leaf">
      <div className="album-leaf-inner messages-content">
        {/* JSXによる表示 */}
        <span className="page-number">
          {String(pageNumber).padStart(2, '0')}
        </span>

        {/* 見出し */}
        <span className="section-label">
          WORDS FROM EVERYONE
        </span>

        <h2>{message.to}</h2>

        {/* メッセージ本文 */}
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
    </div>
  )
}

export default MessagePage