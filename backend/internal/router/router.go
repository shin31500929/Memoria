package router

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shin31500929/Memoria/backend/internal/album"
	"github.com/shin31500929/Memoria/backend/internal/handler"
)

// Dependencies はルーティングに必要なハンドラーの依存関係。
type Dependencies struct {
	DB          handler.DBPinger
	AuthService handler.AuthService
	// RegistrationService は初回登録API。
	RegistrationService handler.RegistrationService
	// RegistrationLimiter は登録APIのレート制限。
	RegistrationLimiter handler.RateLimiter
	FrontendURL         string
	// CookieSecure はCookieにSecure属性を付与するかどうか。
	CookieSecure bool

	// SessionService はAccess Token・Refresh Tokenの管理。
	SessionService handler.SessionService
	// AlbumService はプロジェクト関連の処理。
	AlbumService *album.Service
	// JoinLimiter は招待コードによる参加APIのレート制限。
	JoinLimiter handler.RateLimiter
	// StaticDir はビルド済みフロントエンド（dist）のディレクトリ。空の場合は配信しない。
	StaticDir string
}

func New(deps Dependencies) *gin.Engine {
	r := gin.New() //GinのEnginを新しい生成

	//ミドルウェアの登録
	r.Use(gin.LoggerWithFormatter(logFormatter)) //HTTPリクエストの情報を出力
	r.Use(gin.Recovery())                        //panicが発生した場合に、プログラム全体が以上終了することを防ぐ
	r.Use(securityHeaders)
	// 写真のアップロード以外のmultipartはメモリに展開しすぎないようにする。
	r.MaxMultipartMemory = 12 << 20

	// X-Forwarded-Forを信用しない。リバースプロキシ配下で動かす場合は、
	// そのプロキシのみをSetTrustedProxiesで指定すること（レート制限のIP判定に影響する）。
	_ = r.SetTrustedProxies(nil)

	healthHandler := handler.NewHealthHandler(deps.DB)
	r.GET("/health", healthHandler.Check)

	api := r.Group("/api/v1")

	authHandler := handler.NewAuthHandler(deps.AuthService, deps.FrontendURL, deps.CookieSecure)
	authGroup := api.Group("/auth")
	authGroup.GET("/google", authHandler.StartGoogle)
	authGroup.GET("/google/callback", authHandler.GoogleCallback)

	registrationHandler := handler.NewRegistrationHandler(deps.RegistrationService, deps.RegistrationLimiter, deps.CookieSecure)
	registrationGroup := api.Group("/registration")
	registrationGroup.POST("/verify-invitation", registrationHandler.VerifyInvitation)
	registrationGroup.POST("/complete", registrationHandler.Complete)

	sessionHandler := handler.NewSessionHandler(deps.SessionService, deps.CookieSecure)
	authGroup.POST("/refresh", sessionHandler.Refresh)
	authGroup.POST("/logout", sessionHandler.Logout)

	albumHandler := handler.NewAlbumHandler(deps.AlbumService, deps.JoinLimiter)
	// 写真は署名付きURLで認可するため、Access Tokenを要求しない。
	api.GET("/files/*key", albumHandler.ServeFile)

	protected := api.Group("", sessionHandler.RequireAuth)
	protected.GET("/auth/me", sessionHandler.Me)
	albumHandler.Register(protected)

	if deps.StaticDir != "" {
		r.NoRoute(handler.SPA(deps.StaticDir))
	}

	return r
}

// logFormatter はクエリ文字列を除いてアクセスログを出力する。
// OAuth Callbackのcodeやstateなど、クエリに含まれる秘密情報をログに残さないため。
func logFormatter(param gin.LogFormatterParams) string {
	path, _, _ := strings.Cut(param.Path, "?")
	return fmt.Sprintf("[GIN] %v | %3d | %13v | %15s | %-7s %#v\n%s",
		param.TimeStamp.Format(time.DateTime),
		param.StatusCode,
		param.Latency,
		param.ClientIP,
		param.Method,
		path,
		param.ErrorMessage,
	)
}

// securityHeaders はすべてのレスポンスに共通のセキュリティヘッダーを付与する。
func securityHeaders(c *gin.Context) {
	h := c.Writer.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	c.Next()
}
