
import type { Memory } from "../types/memory";

export function validateMemories(memories: Memory[]): string[] {
  const errors: string[] = [];

  // IDは全アルバムを通して一意にする
  const ids = new Set<string>();

  // 表示順序はアルバムごとに管理する
  const sortOrdersByAlbum = new Map<string, Set<number>>();

  memories.forEach((memory, index) => {
    const position = index + 1;

    // IDの検証
    if (!memory.id.trim()) {
      errors.push(`${position}件目: IDが空です`);
    } else if (ids.has(memory.id)) {
      errors.push(`${position}件目: IDが重複しています (${memory.id})`);
    } else {
      ids.add(memory.id);
    }

    // アルバムIDの検証
    if (!memory.albumId.trim()) {
      errors.push(`${position}件目: アルバムIDが空です`);
    }

    // アルバムごとの表示順序を取得
    let sortOrders = sortOrdersByAlbum.get(memory.albumId);

    if (!sortOrders) {
      sortOrders = new Set<number>();
      sortOrdersByAlbum.set(memory.albumId, sortOrders);
    }

    // 表示順序の検証
    if (!Number.isInteger(memory.sortOrder) || memory.sortOrder < 1) {
      errors.push(`${position}件目: 表示順序が不正です`);
    } else if (sortOrders.has(memory.sortOrder)) {
      errors.push(
        `${position}件目: 表示順序が重複しています (${memory.sortOrder})`,
      );
    } else {
      sortOrders.add(memory.sortOrder);
    }

    // 必須項目の検証
    if (!memory.title.trim()) {
      errors.push(`${position}件目: タイトルが空です`);
    }

    if (!memory.date.trim()) {
      errors.push(`${position}件目: 日付が空です`);
    }

    if (!memory.description.trim()) {
      errors.push(`${position}件目: 説明が空です`);
    }

    if (!memory.photo.trim()) {
      errors.push(`${position}件目: 写真が空です`);
    }

    if (!memory.photoCaption.trim()) {
      errors.push(`${position}件目: 写真のキャプションが空です`);
    }
  });

  return errors;
}
