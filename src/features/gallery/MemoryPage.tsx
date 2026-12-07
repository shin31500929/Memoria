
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

      <img
        className="memory-photo"
        src={memory.photo}
        alt={memory.photoCaption}
      />

      <p>{memory.photoCaption}</p>

      <p>{memory.description}</p>
    </div>
  )
}

export default MemoryPage
