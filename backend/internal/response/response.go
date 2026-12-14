package response

import "github.com/gin-gonic/gin"

// Response はAPIの共通レスポンス形式。
type Response struct {
	Status string `json:"status"`
	// Code はエラーの種別を表す機械判定用のコード（例: INVITATION_INVALID）。
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

// Success は成功レスポンスを返す。
func Success(c *gin.Context, statusCode int, message string, data any) {
	//JSON形式でHTTPレスポンスを返すGinのメソッド
	c.JSON(statusCode, Response{
		Status:  "ok",
		Message: message,
		Data:    data,
	})
}

// Error はエラーレスポンスを返す。
func Error(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, Response{
		Status:  "error",
		Message: message,
	})
}

// ErrorWithCode はエラーコード付きのエラーレスポンスを返す。
// codeはAPI設計書のエラーコード（VALIDATION_ERROR など）を使用する。
func ErrorWithCode(c *gin.Context, statusCode int, code, message string) {
	c.JSON(statusCode, Response{
		Status:  "error",
		Code:    code,
		Message: message,
	})
}
