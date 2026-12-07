
import type { Album } from "../types/album";
import type { AlbumViewer } from "../types/albumViewer";
import type { Viewer } from "../types/viewer";

export function validateAlbumViewers(
  albumViewers: AlbumViewer[],
  albums: Album[],
  viewers: Viewer[],
): string[] {
  const errors: string[] = [];

  const albumIds = new Set(albums.map((album) => album.id));
  const viewerIds = new Set(viewers.map((viewer) => viewer.id));

  const albumViewerIds = new Set<string>();
  const albumViewerPairs = new Set<string>();

  for (const albumViewer of albumViewers) {
    // 必須項目の検証
    if (!albumViewer.id.trim()) {
      errors.push("AlbumViewerのIDが空です。");
    }

    if (!albumViewer.albumId.trim()) {
      errors.push(
        `AlbumViewer ${albumViewer.id}: albumIdが空です。`,
      );
    }

    if (!albumViewer.viewerId.trim()) {
      errors.push(
        `AlbumViewer ${albumViewer.id}: viewerIdが空です。`,
      );
    }

    if (!albumViewer.joinedAt.trim()) {
      errors.push(
        `AlbumViewer ${albumViewer.id}: joinedAtが空です。`,
      );
    }

    // IDの一意性を検証
    if (albumViewerIds.has(albumViewer.id)) {
      errors.push(
        `AlbumViewerのIDが重複しています: ${albumViewer.id}`,
      );
    }

    albumViewerIds.add(albumViewer.id);

    // Albumの存在を検証
    if (!albumIds.has(albumViewer.albumId)) {
      errors.push(
        `AlbumViewer ${albumViewer.id}: 存在しないAlbumです: ${albumViewer.albumId}`,
      );
    }

    // Viewerの存在を検証
    if (!viewerIds.has(albumViewer.viewerId)) {
      errors.push(
        `AlbumViewer ${albumViewer.id}: 存在しないViewerです: ${albumViewer.viewerId}`,
      );
    }

    // 同じAlbumとViewerの組み合わせを検証
    const pairKey = JSON.stringify([albumViewer.albumId, albumViewer.viewerId]);

    if (albumViewerPairs.has(pairKey)) {
      errors.push(
        `Viewerが同じAlbumに重複登録されています: ${pairKey}`,
      );
    }

    albumViewerPairs.add(pairKey);
  }

  return errors;
}
