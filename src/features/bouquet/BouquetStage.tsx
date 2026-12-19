import { useState, type CSSProperties } from "react";
import type { BouquetPhoto } from "../../api/types";
import { BOUQUET_HEIGHT, BOUQUET_WIDTH, bouquetSlots, type Flower } from "./composeBouquet";

type BouquetStageProps = {
  baseUrl: string;
  frontUrl: string;
  slots: (string | null)[];
  photos: BouquetPhoto[];
  /** 抜けるかどうか（順番待ちの写真があるとき）。 */
  canPull: boolean;
  onPull: (slot: number) => string | null;
};

/** 花束の画像上での位置を、親要素に対する % で表す。 */
function placement(f: Flower): CSSProperties {
  return {
    left: `${((f.x - f.r) / BOUQUET_WIDTH) * 100}%`,
    top: `${((f.y - f.r) / BOUQUET_HEIGHT) * 100}%`,
    width: `${((f.r * 2) / BOUQUET_WIDTH) * 100}%`,
  };
}

type Flying = { key: number; slot: number; url: string };

/**
 * 花束：土台の絵の上に写真を並べ、その上に手前の包み紙を重ねる。
 * 写真をタップすると上に軽く投げられて消え、空いたマスに順番待ちの写真が咲く。
 */
function BouquetStage({ baseUrl, frontUrl, slots, photos, canPull, onPull }: BouquetStageProps) {
  const urlById = new Map(photos.map((p) => [p.id, p]));
  const geometry = bouquetSlots();
  // 抜かれて飛んでいる写真と、新しく咲いた写真（アニメーションさせるもの）。
  const [flying, setFlying] = useState<Flying[]>([]);
  const [appearing, setAppearing] = useState<Set<string>>(new Set());

  const pull = (slot: number) => {
    const id = slots[slot];
    const photo = id ? urlById.get(id) : undefined;
    if (!photo || !canPull) return;
    onPull(slot);
    const key = Date.now() + Math.random();
    setFlying((f) => [...f, { key, slot, url: photo.photoUrl }]);
    setAppearing((s) => new Set(s).add(`${slot}`));
  };

  // 奥（上）のマスから手前（下）のマスへ並べ、下の写真が上の写真に少し重なるようにする。
  const order = [...geometry].sort((a, b) => a.y - b.y);

  return (
    <div className="bouquet-stage">
      {baseUrl && <img className="bouquet-layer" src={baseUrl} alt="" />}
      {order.map((f) => {
        const id = slots[f.index];
        const photo = id ? urlById.get(id) : undefined;
        if (!photo) return null;
        const animate = appearing.has(`${f.index}`);
        return (
          <button
            key={`${f.index}-${photo.id}`}
            type="button"
            className={`bouquet-photo${animate ? " appear" : ""}${canPull ? " pullable" : ""}`}
            style={placement(f)}
            aria-label={canPull ? `${photo.uploadedBy.username}さんの写真を抜いて入れ替える` : `${photo.uploadedBy.username}さんの写真`}
            onPointerDown={(e) => e.stopPropagation()}
            onClick={(e) => {
              e.stopPropagation();
              pull(f.index);
            }}
            onAnimationEnd={() =>
              setAppearing((s) => {
                const next = new Set(s);
                next.delete(`${f.index}`);
                return next;
              })
            }
          >
            <img src={photo.photoUrl} alt="" draggable={false} />
          </button>
        );
      })}
      {frontUrl && <img className="bouquet-layer front" src={frontUrl} alt="" />}
      {flying.map((f) => (
        <span
          key={f.key}
          className="bouquet-photo flying"
          style={placement(geometry[f.slot])}
          aria-hidden="true"
          onAnimationEnd={() => setFlying((list) => list.filter((x) => x.key !== f.key))}
        >
          <img src={f.url} alt="" />
        </span>
      ))}
    </div>
  );
}

export default BouquetStage;
