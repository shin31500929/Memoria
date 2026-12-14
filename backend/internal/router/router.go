package router

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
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
}

func New(deps Dependencies) *gin.Engine {
	r := gin.New() //GinのEnginを新しい生成

	//ミドルウェアの登録
	r.Use(gin.LoggerWithFormatter(logFormatter)) //HTTPリクエストの情報を出力
	r.Use(gin.Recovery())                        //panicが発生した場合に、プログラム全体が以上終了することを防ぐ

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
