import type { Memory } from "../../api/types";

type MemoryPageProps = {
  memory: Memory;
  pageNumber: number;
};

/** "2026-04-01" を "2026.04.01" の形式で表示する。 */
function formatDate(date: string) {
  return date.replaceAll("-", ".");
}

function MemoryPage({ memory, pageNumber }: MemoryPageProps) {
  return (
    <div className="album-leaf-inner memory-content">
      <span className="page-number">{String(pageNumber).padStart(2, "0")}</span>

      <span className="section-label">OUR MEMORIES · {formatDate(memory.date)}</span>

      <h2>{memory.title}</h2>

      <img className="memory-photo" src={memory.photoUrl} alt={memory.photoCaption || memory.title} />

      {memory.photoCaption && <p className="photo-caption">{memory.photoCaption}</p>}

      <p className="memory-description">{memory.description}</p>
    </div>
  );
}

export default MemoryPage;
