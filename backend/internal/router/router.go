package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shin31500929/Memoria/backend/internal/handler"
)

func New(db *pgxpool.Pool) *gin.Engine {
	r := gin.New() //GinのEnginを新しい生成

	//ミドルウェアの登録
	r.Use(gin.Logger())   //HTTPリクエストの情報を出力
	r.Use(gin.Recovery()) //panicが発生した場合に、プログラム全体が以上終了することを防ぐ

	healthHandler := handler.NewHealthHandler(db)

	r.GET("/health", healthHandler.Check)

	return r
}
