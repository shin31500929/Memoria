
import { describe, expect, it } from "vitest";
import type { Memory } from "../types/memory";
import { validateMemories } from "./validateMemories";

const createMemory = (overrides: Partial<Memory> = {}): Memory => ({
  id: "memory-001",
  albumId: "album-001",
  sortOrder: 1,
  title: "Our Beginning",
  date: "2026.04",
  description: "忘れられない最初の一日。",
  photo: "/images/memories/example.jpg",
  photoCaption: "The beginning of our story.",
  ...overrides,
});

describe("validateMemories", () => {
  it("正常なMemoryの場合、エラーを返さない", () => {
    expect(validateMemories([createMemory()])).toEqual([]);
  });

  it("IDが空の場合、エラーを返す", () => {
    expect(validateMemories([createMemory({ id: " " })])).toContain(
      "1件目: IDが空です",
    );
  });

  it("IDが重複している場合、エラーを返す", () => {
    const memories = [
      createMemory(),
      createMemory({ id: "memory-001", sortOrder: 2 }),
    ];

    expect(validateMemories(memories)).toContain(
      "2件目: IDが重複しています (memory-001)",
    );
  });

  it("アルバムIDが空の場合、エラーを返す", () => {
    expect(validateMemories([createMemory({ albumId: " " })])).toContain(
      "1件目: アルバムIDが空です",
    );
  });

  it("同じアルバム内で表示順序が重複した場合、エラーを返す", () => {
    const memories = [
      createMemory(),
      createMemory({
        id: "memory-002",
        sortOrder: 1,
      }),
    ];

    expect(validateMemories(memories)).toContain(
      "2件目: 表示順序が重複しています (1)",
    );
  });

  it("異なるアルバムで同じ表示順序を使用できる", () => {
    const memories = [
      createMemory({ albumId: "album-001", sortOrder: 1 }),
      createMemory({
        id: "memory-002",
        albumId: "album-002",
        sortOrder: 1,
      }),
    ];

    expect(validateMemories(memories)).toEqual([]);
  });

  it("0以下の表示順序を検出する", () => {
    expect(validateMemories([createMemory({ sortOrder: 0 })])).toContain(
      "1件目: 表示順序が不正です",
    );
  });

  it("整数ではない表示順序を検出する", () => {
    expect(validateMemories([createMemory({ sortOrder: 1.5 })])).toContain(
      "1件目: 表示順序が不正です",
    );
  });

  it("必須項目が空の場合、エラーを返す", () => {
    const memory = createMemory({
      title: " ",
      date: "",
      description: " ",
      photo: "",
      photoCaption: " ",
    });

    const errors = validateMemories([memory]);

    expect(errors).toContain("1件目: タイトルが空です");
    expect(errors).toContain("1件目: 日付が空です");
    expect(errors).toContain("1件目: 説明が空です");
    expect(errors).toContain("1件目: 写真が空です");
    expect(errors).toContain("1件目: 写真のキャプションが空です");
  });

  it("100件のMemoryを正常に処理できる", () => {
    const memories = Array.from({ length: 100 }, (_, index) =>
      createMemory({
        id: `memory-${index + 1}`,
        sortOrder: index + 1,
      }),
    );

    expect(validateMemories(memories)).toEqual([]);
  });

  it("空の配列の場合、エラーを返さない", () => {
    expect(validateMemories([])).toEqual([]);
  });
});
