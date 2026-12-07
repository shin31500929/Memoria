import { describe, expect, it } from "vitest";
import type { Album } from "../types/album";
import type { Memory } from "../types/memory";
import type { Message } from "../types/message";
import { validateAlbumData } from "./validateAlbumData";

const createAlbum = (overrides: Partial<Album> = {}): Album => ({
  id: "album-001",
  code: "MEMORIA-001",
  title: "Our Memories",
  description: "一緒に過ごした日々を、もう一度。",
  ...overrides,
});

const createMemory = (overrides: Partial<Memory> = {}): Memory => ({
  id: "memory-001",
  albumId: "album-001",
  sortOrder: 1,
  title: "Our Beginning",
  date: "2026.04",
  description: "最初の思い出。",
  photo: "/images/memories/example.jpg",
  photoCaption: "The beginning of our story.",
  ...overrides,
});

const createMessage = (overrides: Partial<Message> = {}): Message => ({
  id: "message-001",
  albumId: "album-001",
  sortOrder: 1,
  from: "A Friend",
  to: "Dear You",
  content: "一緒に過ごした時間は大切な宝物です。",
  signature: "With gratitude.",
  ...overrides,
});

describe("validateAlbumData", () => {
  it("正常なアルバムデータの場合、エラーを返さない", () => {
    const errors = validateAlbumData(
      [createAlbum()],
      [createMemory()],
      [createMessage()],
    );

    expect(errors).toEqual([]);
  });

  it("Album IDが重複している場合、エラーを返す", () => {
    const albums = [
      createAlbum(),
      createAlbum({ id: "album-001", title: "Another Album" }),
    ];

    const errors = validateAlbumData(albums, [], []);

    expect(errors).toContain("Album ID must be unique.");
  });

  it("Album IDが空の場合、エラーを返す", () => {
    const errors = validateAlbumData([createAlbum({ id: "   " })], [], []);

    expect(errors).toContain("Album ID must not be empty.");
  });

  it("Albumタイトルが空の場合、エラーを返す", () => {
    const errors = validateAlbumData([createAlbum({ title: "   " })], [], []);

    expect(errors).toContain("Album title must not be empty: album-001");
  });

  it("Album説明が空の場合、エラーを返す", () => {
    const errors = validateAlbumData(
      [createAlbum({ description: "   " })],
      [],
      [],
    );

    expect(errors).toContain("Album description must not be empty: album-001");
  });

  it("存在しないAlbum IDを参照するMemoryがある場合、エラーを返す", () => {
    const errors = validateAlbumData(
      [createAlbum()],
      [createMemory({ albumId: "album-999" })],
      [],
    );

    expect(errors).toContain("Memory references an unknown album: memory-001");
  });

  it("存在しないAlbum IDを参照するMessageがある場合、エラーを返す", () => {
    const errors = validateAlbumData(
      [createAlbum()],
      [],
      [createMessage({ albumId: "album-999" })],
    );

    expect(errors).toContain(
      "Message references an unknown album: message-001",
    );
  });

  it("複数のアルバムと関連データを正常に処理する", () => {
    const albums = [
      createAlbum(),
      createAlbum({
        id: "album-002",
        code: "MEMORIA-002",
        title: "Another Memories",
      }),
    ];

    const memories = [
      createMemory(),
      createMemory({
        id: "memory-002",
        albumId: "album-002",
        sortOrder: 1,
      }),
    ];

    const messages = [
      createMessage(),
      createMessage({
        id: "message-002",
        albumId: "album-002",
        sortOrder: 1,
      }),
    ];

    expect(validateAlbumData(albums, memories, messages)).toEqual([]);
  });

  it("空の配列の場合、エラーを返さない", () => {
    expect(validateAlbumData([], [], [])).toEqual([]);
  });


  it("Album codeが空の場合、エラーを返す", () => {
    const errors = validateAlbumData(
      [createAlbum({ code: "   " })],
      [],
      [],
    );

    expect(errors).toContain(
      "Album code must not be empty: album-001",
    );
  });

  it("Album codeが重複している場合、エラーを返す", () => {
    const albums = [
      createAlbum(),
      createAlbum({
        id: "album-002",
        code: "MEMORIA-001",
      }),
    ];

    const errors = validateAlbumData(albums, [], []);

    expect(errors).toContain(
      "Album code must be unique: MEMORIA-001",
    );
  });

  it("大文字・小文字が異なる同じAlbum codeを重複として検出する", () => {
    const albums = [
      createAlbum({ code: "MEMORIA-001" }),
      createAlbum({
        id: "album-002",
        code: "memoria-001",
      }),
    ];

    const errors = validateAlbumData(albums, [], []);

    expect(errors).toContain(
      "Album code must be unique: memoria-001",
    );
  });

});
