import { albums } from "./albums";
import { memories } from "./memories";
import { messages } from "./messages";
import { viewers } from "./viewers";
import { albumViewers } from "./albumViewers";
import { authIdentities } from "./authIdentities";
import { validateAuthIdentities } from "../validation/validateAuthIdentities";

import { validateAlbumData } from "./validateAlbumData";
import { validateMessages } from "../validation/validateMessages";
import { validateMemories } from "../validation/validateMemories";
import { validateAlbumViewers } from "../validation/validateAlbumViewers";

const validationErrors = [
  ...validateAlbumData(albums, memories, messages),
  ...validateMemories(memories),
  ...validateMessages(messages),
  ...validateAlbumViewers(albumViewers, albums, viewers),
  ...validateAuthIdentities(authIdentities, viewers),
];

if (validationErrors.length > 0) {
  throw new Error(
    `Album data validation failed:\n${validationErrors.join("\n")}`,
  );
}

export {
  albums,
  memories,
  messages,
  viewers,
  albumViewers,
  authIdentities,
};
