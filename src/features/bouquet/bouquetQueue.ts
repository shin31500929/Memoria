import { BOUQUET_SLOTS } from "./composeBouquet";

/**
 * 花束の表示状態。slots[マス番号] がそのマスに表示している写真のID（null は花）。
 * queue は表示を待っている写真のID（先頭から順に表示される）。
 */
export type BouquetQueueState = {
  slots: (string | null)[];
  queue: string[];
};

export const emptyQueueState = (): BouquetQueueState => ({
  slots: Array.from({ length: BOUQUET_SLOTS }, () => null),
  queue: [],
});

/**
 * 写真の一覧（追加された順）に合わせて表示状態を更新する。
 * なくなった写真は外し、空いたマスには順番待ちの写真を入れる。新しい写真は空いたマスか、順番待ちの最後に入る。
 */
export function syncQueue(state: BouquetQueueState, ids: string[]): BouquetQueueState {
  const exists = new Set(ids);
  const slots = state.slots.map((id) => (id && exists.has(id) ? id : null));
  const queue = state.queue.filter((id) => exists.has(id));
  const known = new Set([...slots.filter((id): id is string => id !== null), ...queue]);
  for (const id of ids) {
    if (!known.has(id)) queue.push(id);
  }
  for (let i = 0; i < slots.length && queue.length > 0; i++) {
    if (slots[i] === null) slots[i] = queue.shift() ?? null;
  }
  return { slots, queue };
}

/**
 * マス slot の写真を抜く。抜いた写真は順番待ちの最後に回り、そのマスには順番待ちの先頭の写真が入る。
 * 順番待ちがなければ、抜いた写真がそのまま戻る。
 */
export function pullFromQueue(state: BouquetQueueState, slot: number): BouquetQueueState {
  const out = state.slots[slot];
  if (!out) return state;
  const queue = [...state.queue, out];
  const next = queue.shift() ?? null;
  const slots = [...state.slots];
  slots[slot] = next;
  return { slots, queue };
}
