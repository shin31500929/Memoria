// Package album はプロジェクト（DB上はalbums）と、その配下の思い出・メッセージ・
// 花束写真・招待コード・参加者を扱う。認可（ホスト/ビュワー）の判定もこのパッケージで行う。
package album

import (
	"errors"
	"time"
)

// Role はプロジェクトごとのロール。
type Role string

const (
	// RoleHost はプロジェクトの作成者。編集・削除・招待コードの発行ができる。
	RoleHost Role = "host"
	// RoleViewer は招待コードで参加したユーザー。閲覧と花束写真の投稿ができる。
	RoleViewer Role = "viewer"
)

// 入力値の上限。
const (
	MaxTitleLength       = 100
	MaxDescriptionLength = 500
	MaxMemoryTitleLength = 100
	MaxMemoryTextLength  = 1000
	MaxCaptionLength     = 200
	MaxNameLength        = 50
	MaxMessageLength     = 2000
	MaxHostedAlbums      = 20
	MaxMemoriesPerAlbum  = 100
	MaxMessagesPerAlbum  = 100
	MaxBouquetPerAlbum   = 300 // 花束に載るのは先頭100枚。残りはフロントの別ページに並べる
	MaxBouquetPerViewer  = 10
	MaxActiveInvitations = 20
	DefaultInvitationTTL = 7 * 24 * time.Hour
	MaxInvitationTTL     = 30 * 24 * time.Hour
	MaxPhotoBytes        = 10 << 20
)

// エラー。ハンドラーはこの種別でHTTPステータスとエラーコードを決定する。
var (
	// ErrNotFound はプロジェクトが存在しない、または参加していないこと（存在を開示しない）。
	ErrNotFound = errors.New("album: not found")
	// ErrForbidden は参加しているが権限がないこと。
	ErrForbidden = errors.New("album: forbidden")
	// ErrLimitExceeded は件数の上限を超えたこと。
	ErrLimitExceeded     = errors.New("album: limit exceeded")
	ErrInvitationInvalid = errors.New("album: invitation invalid")
	ErrInvitationExpired = errors.New("album: invitation expired")
	ErrHostCannotLeave   = errors.New("album: host cannot leave")
	ErrInvalidOrder      = errors.New("album: invalid order")
	ErrUnsupportedPhoto  = errors.New("album: unsupported photo")
)

// ValidationError は入力値の検証エラー。Fieldは対象の項目名。
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return "album: invalid " + e.Field + ": " + e.Message }

// Album はプロジェクトの概要。
type Album struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Role        Role      `json:"role"`
	HostName    string    `json:"hostName"`
	MemberCount int       `json:"memberCount"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Memory は思い出のページ（写真とテキスト）。
type Memory struct {
	ID           string `json:"id"`
	SortOrder    int    `json:"sortOrder"`
	Title        string `json:"title"`
	Date         string `json:"date"`
	Description  string `json:"description"`
	PhotoURL     string `json:"photoUrl"`
	PhotoCaption string `json:"photoCaption"`
	photoKey     string
}

// Message はメッセージのページ。
type Message struct {
	ID            string `json:"id"`
	SortOrder     int    `json:"sortOrder"`
	SenderName    string `json:"senderName"`
	RecipientName string `json:"recipientName"`
	Content       string `json:"content"`
	Signature     string `json:"signature"`
}

// Person は参加者の公開情報。
type Person struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// BouquetPhoto は花束ページの写真。
type BouquetPhoto struct {
	ID         string    `json:"id"`
	PhotoURL   string    `json:"photoUrl"`
	UploadedBy Person    `json:"uploadedBy"`
	CanDelete  bool      `json:"canDelete"`
	CreatedAt  time.Time `json:"createdAt"`
}

// Detail はプロジェクトの全ページの内容。
type Detail struct {
	Album    Album          `json:"album"`
	Memories []Memory       `json:"memories"`
	Messages []Message      `json:"messages"`
	Bouquet  []BouquetPhoto `json:"bouquet"`
}

// Member は参加者。
type Member struct {
	Person
	Role     Role      `json:"role"`
	JoinedAt time.Time `json:"joinedAt"`
}

// Invitation は発行済みの招待コード（平文は発行時にしか返さない）。
type Invitation struct {
	ID        string     `json:"id"`
	ExpiresAt time.Time  `json:"expiresAt"`
	RevokedAt *time.Time `json:"revokedAt"`
	CreatedAt time.Time  `json:"createdAt"`
}

// IssuedInvitation は発行直後の招待コード。
type IssuedInvitation struct {
	Invitation
	Code string `json:"code"`
}

// Photo はアップロードされた写真（ハンドラーで形式を検証済み）。
type Photo struct {
	Data        []byte
	ContentType string
}

// AlbumInput はプロジェクトの作成・更新の入力。
type AlbumInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// MemoryInput は思い出の作成・更新の入力。
type MemoryInput struct {
	Title        string
	Date         string
	Description  string
	PhotoCaption string
}

// MessageInput はメッセージの作成・更新の入力。
type MessageInput struct {
	SenderName    string `json:"senderName"`
	RecipientName string `json:"recipientName"`
	Content       string `json:"content"`
	Signature     string `json:"signature"`
}
