package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/shin31500929/Memoria/backend/internal/auth"
	"github.com/shin31500929/Memoria/backend/internal/database"
	"github.com/shin31500929/Memoria/backend/internal/ratelimit"
	"github.com/shin31500929/Memoria/backend/internal/registration"
	"github.com/shin31500929/Memoria/backend/internal/router"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// .envを読み込む。本番環境では環境変数を直接利用する。
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to load .env: %w", err)
	}

	// OSからの終了シグナルを受け取る。
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// DB接続設定を読み込む。
	cfg, err := database.LoadConfigFromEnv()
	if err != nil {
		return fmt.Errorf("failed to load database config: %w", err)
	}

	// DB接続プールを生成する。
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	pool, err := database.NewPool(dbCtx, cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer pool.Close()

	log.Println("Successfully connected to PostgreSQL")

	// 認証設定を読み込む。
	authCfg, err := auth.LoadConfigFromEnv()
	if err != nil {
		return fmt.Errorf("failed to load auth config: %w", err)
	}

	googleClient := auth.NewGoogleClient(ctx, authCfg, auth.DefaultGoogleEndpoints())
	authService := auth.NewService(auth.NewPostgresStore(pool), googleClient, authCfg.EncryptionKey)

	// 招待コードのハッシュ化に使用する秘密鍵を読み込む。
	invitationSecret, err := registration.LoadInvitationSecretFromEnv()
	if err != nil {
		return fmt.Errorf("failed to load invitation config: %w", err)
	}

	// Gin Routerを生成する。
	r := router.New(router.Dependencies{
		DB:                  pool,
		AuthService:         authService,
		RegistrationService: registration.NewService(registration.NewPostgresStore(pool), invitationSecret),
		// 登録APIは接続元IP・登録用セッションごとに10分間で10回までに制限する。
		RegistrationLimiter: ratelimit.New(10, 10*time.Minute),
		FrontendURL:         authCfg.FrontendURL,
		CookieSecure:        authCfg.CookieSecure,
	})

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// HTTPサーバーを別のgoroutineで起動する。
	serverErr := make(chan error, 1)

	go func() {
		log.Printf("HTTP server listening on port %s", port)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server failed: %w", err)
		}
		return nil

	case <-ctx.Done():
		log.Println("Shutting down HTTP server...")

		// 最大10秒以内にHTTPサーバーを終了する。
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("failed to shutdown HTTP server: %w", err)
		}

		if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server failed during shutdown: %w", err)
		}

		log.Println("HTTP server stopped")
		return nil
	}
}
