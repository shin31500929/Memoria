// Package migrations はDBマイグレーションのSQLファイルを埋め込む。
package migrations

import "embed"

// FS はマイグレーションファイル（*.sql）。
//
//go:embed *.sql
var FS embed.FS
