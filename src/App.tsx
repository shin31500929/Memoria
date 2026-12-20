import { Navigate, Route, Routes } from "react-router-dom";
import RequireLogin from "./components/RequireLogin";
import AlbumEditPage from "./pages/AlbumEditPage";
import AlbumPage from "./pages/AlbumPage";
import AccountPage from "./pages/AccountPage";
import AlbumsPage from "./pages/AlbumsPage";
import JoinPage from "./pages/JoinPage";
import { PrivacyPolicyPage, TermsPage } from "./pages/LegalPage";
import LandingPage from "./pages/LandingPage";
import LoginPage from "./pages/LoginPage";
import RegisterPage from "./pages/RegisterPage";

function App() {
  return (
    <Routes>
      <Route
        path="/"
        element={
          <RequireLogin>
            <LandingPage />
          </RequireLogin>
        }
      />
      {/* ログイン不要なのは、ログイン画面・Google ログイン直後の初回登録画面・規約類のみ */}
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />
      <Route
        path="/join"
        element={
          <RequireLogin>
            <JoinPage />
          </RequireLogin>
        }
      />
      <Route
        path="/account"
        element={
          <RequireLogin>
            <AccountPage />
          </RequireLogin>
        }
      />
      <Route path="/privacy" element={<PrivacyPolicyPage />} />
      <Route path="/terms" element={<TermsPage />} />
      <Route
        path="/albums"
        element={
          <RequireLogin>
            <AlbumsPage />
          </RequireLogin>
        }
      />
      <Route
        path="/albums/:albumId"
        element={
          <RequireLogin>
            <AlbumPage />
          </RequireLogin>
        }
      />
      <Route
        path="/albums/:albumId/edit"
        element={
          <RequireLogin>
            <AlbumEditPage />
          </RequireLogin>
        }
      />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}

export default App;
