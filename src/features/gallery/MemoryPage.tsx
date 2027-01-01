import type { Memory } from "../../api/types";
import CollagePage from "../collage/CollagePage";
import { formatDate } from "./formatDate";

type MemoryPageProps = {
  memory: Memory;
  pageNumber: number;
};

/** 思い出のページ。種類に合わせて、写真1枚のページかコラージュを表示する。 */
function MemoryPage({ memory, pageNumber }: MemoryPageProps) {
  if (memory.kind === "collage") {
    return (
      <CollagePage
        title={memory.title}
        date={memory.date}
        description={memory.description}
        layout={memory.layout || "grid"}
        photoUrls={memory.photos.map((p) => p.photoUrl)}
        pageNumber={pageNumber}
      />
    );
  }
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
