import { albums } from "./albums";
import { memories } from "./memories";
import { messages } from "./messages";
import { validateAlbumData } from "./validateAlbumData";

const validationErrors = validateAlbumData(
  albums,
  memories,
  messages,
);

if (validationErrors.length > 0) {
  throw new Error(
    `Album data validation failed:\n${validationErrors.join("\n")}`,
  );
}

export { albums, memories, messages };