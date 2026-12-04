
import { useState } from 'react'
import LandingPage from './pages/LandingPage'
import AlbumPage from './pages/AlbumPage'

type CurrentPage = 'landing' | 'album'

function App() {
  const [currentPage, setCurrentPage] =
    useState<CurrentPage>('landing')

  if (currentPage === 'album') {
    return (
      <AlbumPage
        onBack={() => setCurrentPage('landing')}
      />
    )
  }

  return (
    <LandingPage
      onOpenAlbum={() => setCurrentPage('album')}
    />
  )
}

export default App
