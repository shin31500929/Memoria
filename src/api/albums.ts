import { api } from "./client";
import type {
  Album,
  AlbumDetail,
  BouquetPhoto,
  CollageInput,
  Guest,
  GuestCode,
  Invitation,
  IssuedInvitation,
  Member,
  Memory,
  MemoryInput,
  Message,
  MessageInput,
  Viewer,
} from "./types";

export const listAlbums = () => api<{ albums: Album[] }>("/albums").then((d) => d.albums);

export const createAlbum = (title: string, description: string) =>
  api<{ album: Album }>("/albums", { json: { title, description } }).then((d) => d.album);

export const getAlbum = (albumId: string) => api<AlbumDetail>(`/albums/${albumId}`);

export const updateAlbum = (albumId: string, title: string, description: string) =>
  api<{ album: Album }>(`/albums/${albumId}`, { method: "PATCH", json: { title, description } }).then(
    (d) => d.album,
  );

export const deleteAlbum = (albumId: string) => api<void>(`/albums/${albumId}`, { method: "DELETE" });

/** このプロジェクトでの自分の表示名を設定する。 */
export const setDisplayName = (albumId: string, displayName: string) =>
  api<{ album: Album }>(`/albums/${albumId}/membership`, { method: "PATCH", json: { displayName } }).then(
    (d) => d.album,
  );

export const leaveAlbum = (albumId: string) =>
  api<void>(`/albums/${albumId}/membership`, { method: "DELETE" });

export const joinAlbum = (invitationCode: string, displayName = "") =>
  api<{ album: Album; alreadyMember: boolean }>("/albums/join", { json: { invitationCode, displayName } });


/** アカウントのユーザー名を変更する。 */
export const updateAccount = (username: string) =>
  api<{ viewer: Viewer }>("/account", { method: "PATCH", json: { username } }).then((d) => d.viewer);

export const listMembers = (albumId: string) =>
  api<{ members: Member[] }>(`/albums/${albumId}/members`).then((d) => d.members);

export const removeMember = (albumId: string, memberId: string) =>
  api<void>(`/albums/${albumId}/members/${memberId}`, { method: "DELETE" });

export const listInvitations = (albumId: string) =>
  api<{ invitations: Invitation[] }>(`/albums/${albumId}/invitations`).then((d) => d.invitations);

export const createInvitation = (
  albumId: string,
  expiresInDays: number,
  role: "viewer" | "host" = "viewer",
  name = "",
) =>
  api<{ invitation: IssuedInvitation }>(`/albums/${albumId}/invitations`, {
    json: { expiresInDays, role, name },
  }).then((d) => d.invitation);

export const revokeInvitation = (albumId: string, invitationId: string) =>
  api<void>(`/albums/${albumId}/invitations/${invitationId}`, { method: "DELETE" });

export const listGuests = (albumId: string) =>
  api<{ guests: Guest[] }>(`/albums/${albumId}/guests`).then((d) => d.guests);

export const createGuest = (albumId: string, name: string) =>
  api<{ guest: Guest }>(`/albums/${albumId}/guests`, { json: { name } }).then((d) => d.guest);

export const updateGuest = (albumId: string, guestId: string, name: string) =>
  api<{ guest: Guest }>(`/albums/${albumId}/guests/${guestId}`, { method: "PATCH", json: { name } }).then(
    (d) => d.guest,
  );

export const deleteGuest = (albumId: string, guestId: string) =>
  api<void>(`/albums/${albumId}/guests/${guestId}`, { method: "DELETE" });

export const issueGuestInvitation = (albumId: string, guestId: string, expiresInDays: number) =>
  api<{ invitation: GuestCode }>(`/albums/${albumId}/guests/${guestId}/invitation`, {
    json: { expiresInDays },
  }).then((d) => d.invitation);

function memoryForm(input: MemoryInput, photo: Blob | null): FormData {
  const form = new FormData();
  form.set("title", input.title);
  form.set("date", input.date);
  form.set("description", input.description);
  form.set("photoCaption", input.photoCaption);
  if (photo) {
    form.set("photo", photo, photo.type === "image/webp" ? "photo.webp" : "photo.jpg");
  }
  return form;
}

export const createMemory = (albumId: string, input: MemoryInput, photo: Blob) =>
  api<{ memory: Memory }>(`/albums/${albumId}/memories`, { form: memoryForm(input, photo) }).then(
    (d) => d.memory,
  );

export const updateMemory = (albumId: string, memoryId: string, input: MemoryInput, photo: Blob | null) =>
  api<{ memory: Memory }>(`/albums/${albumId}/memories/${memoryId}`, {
    method: "PATCH",
    form: memoryForm(input, photo),
  }).then((d) => d.memory);

function collageForm(input: CollageInput): FormData {
  const form = new FormData();
  form.set("title", input.title);
  form.set("date", input.date);
  form.set("description", input.description);
  form.set("layout", input.layout);
  for (const photo of input.photos) {
    if (typeof photo === "string") {
      form.append("photoOrder", photo);
    } else {
      form.append("photoOrder", "new");
      form.append("photos", photo, photo.type === "image/webp" ? "photo.webp" : "photo.jpg");
    }
  }
  return form;
}

export const createCollage = (albumId: string, input: CollageInput) =>
  api<{ memory: Memory }>(`/albums/${albumId}/collages`, { form: collageForm(input) }).then((d) => d.memory);

export const updateCollage = (albumId: string, memoryId: string, input: CollageInput) =>
  api<{ memory: Memory }>(`/albums/${albumId}/collages/${memoryId}`, {
    method: "PATCH",
    form: collageForm(input),
  }).then((d) => d.memory);

/** 思い出のページを削除する（コラージュも同じ）。 */
export const deleteMemory = (albumId: string, memoryId: string) =>
  api<void>(`/albums/${albumId}/memories/${memoryId}`, { method: "DELETE" });

export const reorderMemories = (albumId: string, ids: string[]) =>
  api<void>(`/albums/${albumId}/memories/order`, { method: "PUT", json: { ids } });

export const createMessage = (albumId: string, input: MessageInput) =>
  api<{ message: Message }>(`/albums/${albumId}/messages`, { json: input }).then((d) => d.message);

export const updateMessage = (albumId: string, messageId: string, input: MessageInput) =>
  api<{ message: Message }>(`/albums/${albumId}/messages/${messageId}`, {
    method: "PATCH",
    json: input,
  }).then((d) => d.message);

export const deleteMessage = (albumId: string, messageId: string) =>
  api<void>(`/albums/${albumId}/messages/${messageId}`, { method: "DELETE" });

export const reorderMessages = (albumId: string, ids: string[]) =>
  api<void>(`/albums/${albumId}/messages/order`, { method: "PUT", json: { ids } });

export function addBouquetPhoto(albumId: string, photo: Blob) {
  const form = new FormData();
  form.set("photo", photo, photo.type === "image/webp" ? "photo.webp" : "photo.jpg");
  return api<{ photo: BouquetPhoto }>(`/albums/${albumId}/bouquet`, { form }).then((d) => d.photo);
}

/** 自分が追加した花束の写真を、別の写真に差し替える。 */
export function replaceBouquetPhoto(albumId: string, photoId: string, photo: Blob) {
  const form = new FormData();
  form.set("photo", photo, photo.type === "image/webp" ? "photo.webp" : "photo.jpg");
  return api<{ photo: BouquetPhoto }>(`/albums/${albumId}/bouquet/${photoId}`, { method: "PUT", form }).then(
    (d) => d.photo,
  );
}

export const deleteBouquetPhoto = (albumId: string, photoId: string) =>
  api<void>(`/albums/${albumId}/bouquet/${photoId}`, { method: "DELETE" });
