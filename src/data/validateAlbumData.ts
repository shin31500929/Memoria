import type { Album } from "../types/album";
import type { Memory } from "../types/memory";
import type { Message } from "../types/message";

export function validateAlbumData(
  albums: Album[],
  memories: Memory[],
  messages: Message[],
): string[] {
  const errors: string[] = [];

  const albumIds = new Set(albums.map((album) => album.id));
  const albumCodes = new Set<string>();

  if (albumIds.size !== albums.length) {
    errors.push("Album ID must be unique.");
  }

  albums.forEach((album) => {
    if (!album.id.trim()) {
      errors.push("Album ID must not be empty.");
    }

    // 参加コードの検証
    const normalizedCode = album.code.trim().toUpperCase();

    if (!normalizedCode) {
      errors.push(`Album code must not be empty: ${album.id}`);
    } else if (albumCodes.has(normalizedCode)) {
      errors.push(`Album code must be unique: ${album.code}`);
    } else {
      albumCodes.add(normalizedCode);
    }

    if (!album.title.trim()) {
      errors.push(`Album title must not be empty: ${album.id}`);
    }

    if (!album.description.trim()) {
      errors.push(`Album description must not be empty: ${album.id}`);
    }
  });

  memories.forEach((memory) => {
    if (!albumIds.has(memory.albumId)) {
      errors.push(`Memory references an unknown album: ${memory.id}`);
    }
  });

  messages.forEach((message) => {
    if (!albumIds.has(message.albumId)) {
      errors.push(`Message references an unknown album: ${message.id}`);
    }
  });

  return errors;
}
