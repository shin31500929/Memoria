
import type { Memory } from '../../types/memory'

type MemoryPageProps = {
  memory: Memory
  pageNumber: number
}

function MemoryPage({ memory, pageNumber }: MemoryPageProps) {
  return (
    <div className="album-leaf-inner memory-content">
      <span className="page-number">
        {String(pageNumber).padStart(2, '0')}
      </span>

      <span className="section-label">
        OUR MEMORIES · {memory.date}
      </span>

      <h2>{memory.title}</h2>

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
  )
}

export default MemoryPage
