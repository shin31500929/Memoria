
import { describe, expect, it } from "vitest";
import type { Album } from "../types/album";
import type { AlbumViewer } from "../types/albumViewer";
import type { Viewer } from "../types/viewer";
import { validateAlbumViewers } from "./validateAlbumViewers";

function createAlbum(overrides: Partial<Album> = {}): Album {
  return {
    id: "album-001",
    code: "MEMORIA-001",
    title: "Our Memories",
    description: "一緒に過ごした日々を、もう一度。",
    ...overrides,
  };
}

function createViewer(overrides: Partial<Viewer> = {}): Viewer {
  return {
    id: "viewer-001",
    createdAt: "2026-12-08T00:00:00.000Z",
    updatedAt: "2026-12-08T00:00:00.000Z",
    ...overrides,
  };
}

function createAlbumViewer(
  overrides: Partial<AlbumViewer> = {},
): AlbumViewer {
  return {
    id: "album-viewer-001",
    albumId: "album-001",
    viewerId: "viewer-001",
    joinedAt: "2026-12-08T00:00:00.000Z",
    ...overrides,
  };
}

describe("validateAlbumViewers", () => {
  const albums = [createAlbum()];
  const viewers = [createViewer()];

  it("正常なデータの場合、エラーを返さない", () => {
    const albumViewers = [createAlbumViewer()];

    expect(
      validateAlbumViewers(albumViewers, albums, viewers),
    ).toEqual([]);
  });

  it("AlbumViewerのIDが重複している場合、エラーを返す", () => {
    const albumViewers = [
      createAlbumViewer(),
      createAlbumViewer({ albumId: "album-002" }),
    ];

    const errors = validateAlbumViewers(
      albumViewers,
      [...albums, createAlbum({ id: "album-002" })],
      viewers,
    );

    expect(errors).toContain(
      "AlbumViewerのIDが重複しています: album-viewer-001",
    );
  });

  it("IDが空の場合、エラーを返す", () => {
    const albumViewers = [createAlbumViewer({ id: " " })];

    const errors = validateAlbumViewers(
      albumViewers,
      albums,
      viewers,
    );

    expect(errors).toContain("AlbumViewerのIDが空です。");
  });

  it("albumIdが空の場合、エラーを返す", () => {
    const albumViewers = [createAlbumViewer({ albumId: " " })];

    const errors = validateAlbumViewers(
      albumViewers,
      albums,
      viewers,
    );

    expect(errors).toContain(
      "AlbumViewer album-viewer-001: albumIdが空です。",
    );
  });

  it("viewerIdが空の場合、エラーを返す", () => {
    const albumViewers = [createAlbumViewer({ viewerId: " " })];

    const errors = validateAlbumViewers(
      albumViewers,
      albums,
      viewers,
    );

    expect(errors).toContain(
      "AlbumViewer album-viewer-001: viewerIdが空です。",
    );
  });

  it("joinedAtが空の場合、エラーを返す", () => {
    const albumViewers = [createAlbumViewer({ joinedAt: " " })];

    const errors = validateAlbumViewers(
      albumViewers,
      albums,
      viewers,
    );

    expect(errors).toContain(
      "AlbumViewer album-viewer-001: joinedAtが空です。",
    );
  });

  it("存在しないAlbumが指定された場合、エラーを返す", () => {
    const albumViewers = [
      createAlbumViewer({ albumId: "album-999" }),
    ];

    const errors = validateAlbumViewers(
      albumViewers,
      albums,
      viewers,
    );

    expect(errors).toContain(
      "AlbumViewer album-viewer-001: 存在しないAlbumです: album-999",
    );
  });

  it("存在しないViewerが指定された場合、エラーを返す", () => {
    const albumViewers = [
      createAlbumViewer({ viewerId: "viewer-999" }),
    ];

    const errors = validateAlbumViewers(
      albumViewers,
      albums,
      viewers,
    );

    expect(errors).toContain(
      "AlbumViewer album-viewer-001: 存在しないViewerです: viewer-999",
    );
  });

  it("同じViewerが同じAlbumに重複登録されている場合、エラーを返す", () => {
    const albumViewers = [
      createAlbumViewer(),
      createAlbumViewer({ id: "album-viewer-002" }),
    ];

    const errors = validateAlbumViewers(
      albumViewers,
      albums,
      viewers,
    );

    expect(errors).toContain(
      'Viewerが同じAlbumに重複登録されています: ["album-001","viewer-001"]',
    );
  });

  it("区切り文字を含む異なる組み合わせを重複として扱わない", () => {
    const albumViewers = [
      createAlbumViewer({ albumId: "a:b", viewerId: "c" }),
      createAlbumViewer({
        id: "album-viewer-002",
        albumId: "a",
        viewerId: "b:c",
      }),
    ];

    const errors = validateAlbumViewers(
      albumViewers,
      [createAlbum({ id: "a:b" }), createAlbum({ id: "a" })],
      [createViewer({ id: "c" }), createViewer({ id: "b:c" })],
    );

    expect(errors).toEqual([]);
  });

  it("同じViewerが異なるAlbumに参加する場合、エラーを返さない", () => {
    const albumViewers = [
      createAlbumViewer(),
      createAlbumViewer({
        id: "album-viewer-002",
        albumId: "album-002",
      }),
    ];

    const errors = validateAlbumViewers(
      albumViewers,
      [...albums, createAlbum({ id: "album-002" })],
      viewers,
    );

    expect(errors).toEqual([]);
  });
});
