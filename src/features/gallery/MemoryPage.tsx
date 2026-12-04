import type { Memory } from '../../types/memory'

//Propsの型定義
type MemoryPageProps = {
  memory: Memory
  pageNumber: number
}

//関数コンポーネントの定義
function MemoryPage({ memory, pageNumber }: MemoryPageProps) {
  return (
    <div className="album-leaf">
      <div className="album-leaf-inner memory-content">
        {/* pageNumber:文字列操作 */}
        <span className="page-number">
          {String(pageNumber).padStart(2, '0')}
        </span>

        {/* memory.date:オブジェクトのプロパティへのアクセス */}
        <span className="section-label">
          OUR MEMORIES · {memory.date}
        </span>

        <h2>{memory.title}</h2>

        {/* 三項演算子：写真の有無による表示切り替え */}
        {memory.photo ? (
          <img
            className="memory-photo"
            src={memory.photo}
            alt={memory.title}
          />
        ) : (
          <div className="memory-photo memory-photo-placeholder">
            <span>PHOTO</span>
          </div>
        )}

        <p className="photo-caption">
          {memory.photoCaption}
        </p>

        <p className="memory-description">
          {memory.description}
        </p>
      </div>
    </div>
  )
}

export default MemoryPage