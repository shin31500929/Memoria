import { albums } from "./albums";
import { memories } from "./memories";
import { messages } from "./messages";
import { validateAlbumData } from "./validateAlbumData";
import { validateMessages } from "../validation/validateMessages";
import { validateMemories } from "../validation/validateMemories";

const validationErrors = [
  ...validateAlbumData(albums, memories, messages),
  ...validateMemories(memories),
  ...validateMessages(messages),
];

if (validationErrors.length > 0) {
  throw new Error(
    `Album data validation failed:\n${validationErrors.join("\n")}`,
  );
}

export { albums, memories, messages };
