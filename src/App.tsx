import { useState } from "react";
import LandingPage from "./pages/LandingPage";
import AlbumPage from "./pages/AlbumPage";
import { albums } from "./data";

type CurrentPage = "landing" | "album";

function App() {
  //useStateによる状態管理
  const [currentPage, setCurrentPage] = useState<CurrentPage>("landing");
  const [selectedAlbumId, setSelectedAlbumId] = useState<string>(
    albums[0]?.id ?? "",
  );

  const handleOpenAlbum = (albumId?: string) => {
    setSelectedAlbumId(albumId ?? albums[0]?.id ?? "");
    setCurrentPage("album");
  };

  //条件分岐
  if (currentPage === "album") {
    return (
      <AlbumPage
        albumId={selectedAlbumId}
        onBack={() => setCurrentPage("landing")}
      />
    );
  }
  //LandingPageの表示
  return <LandingPage onOpenAlbum={handleOpenAlbum} />;
}

export default App;
