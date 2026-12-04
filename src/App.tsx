
import { useState } from 'react'
import LandingPage from './pages/LandingPage'
import AlbumPage from './pages/AlbumPage'

type CurrentPage = 'landing' | 'album'

function App() {
  //useStateによる状態管理
  const [currentPage, setCurrentPage] =
    useState<CurrentPage>('landing')

  //条件分岐
  if (currentPage === 'album') {
    return (
      <AlbumPage
        onBack={() => setCurrentPage('landing')}
      />
    )
  }
  //LandingPageの表示
  return (
    <LandingPage
      onOpenAlbum={() => setCurrentPage('album')}
    />
  )
}

export default App
