import { Link, useNavigate } from "react-router-dom";
import { useAuth } from "../auth/AuthContext";

/** 全ページ共通のヘッダー。 */
function SiteHeader({ caption = "A COLLECTION OF MEMORIES" }: { caption?: string }) {
  const { status, viewer, logout } = useAuth();
  const navigate = useNavigate();

  return (
    <header className="header">
      <Link to={status === "authenticated" ? "/albums" : "/login"} className="brand">
        memoria<span>.</span>
      </Link>

      {status === "authenticated" && viewer ? (
        <div className="header-user">
          <Link to="/account" className="header-username" title="アカウント設定">
            {viewer.username}
          </Link>
          <button
            type="button"
            className="text-button"
            onClick={async () => {
              await logout();
              navigate("/login");
            }}
          >
            ログアウト
          </button>
        </div>
      ) : (
        <span className="header-caption">{caption}</span>
      )}
    </header>
  );
}

export default SiteHeader;
