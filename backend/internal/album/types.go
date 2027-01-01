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
	// RoleHost はプロジェクトの作成者と、ホスト用の招待コードで参加したユーザー。
	// 編集・削除・招待コードの発行ができる。
	RoleHost Role = "host"
	// RoleViewer は招待コードで参加したユーザー。閲覧と花束写真の投稿ができる。
	RoleViewer Role = "viewer"
	// RoleGuest はゲスト用の招待コードで参加したユーザー（メッセージを贈る相手）。
	// 自分宛てと宛先なしのメッセージだけを閲覧でき、花束写真の投稿ができる。
	RoleGuest Role = "guest"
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
	MinCollagePhotos     = 2
	MaxCollagePhotos     = 9
	MaxBouquetPerAlbum   = 300 // 花束に咲くのは60枚まで。残りはフロントの待ち行列で入れ替える
	MaxGuestsPerAlbum    = 100
	MaxHostsPerAlbum     = 10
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
	// ErrHostCannotLeave はただ1人のホストが退出しようとしたこと。
	ErrHostCannotLeave  = errors.New("album: host cannot leave")
	ErrInvalidOrder     = errors.New("album: invalid order")
	ErrUnsupportedPhoto = errors.New("album: unsupported photo")
	// ErrGuestInUse はメッセージの宛先になっているゲストを削除しようとしたこと。
	ErrGuestInUse = errors.New("album: guest is a message recipient")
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
	// DisplayName はこのプロジェクトでの自分の表示名（未設定ならアカウントのユーザー名）。
	DisplayName string `json:"displayName"`
	// NameConfirmed は本人が表示名を設定したか。招待コードで参加した直後はfalseで、はじめて閲覧するときに設定する。
	NameConfirmed bool `json:"nameConfirmed"`
}

// MemoryKind は思い出のページの種類。
type MemoryKind string

const (
	// MemoryKindPhoto は写真1枚のページ。
	MemoryKindPhoto MemoryKind = "photo"
	// MemoryKindCollage は複数の写真を並べたページ。
	MemoryKindCollage MemoryKind = "collage"
)

// CollagePhoto はコラージュの写真。
type CollagePhoto struct {
	ID       string `json:"id"`
	PhotoURL string `json:"photoUrl"`
}

// Memory は思い出のページ（写真とテキスト）。コラージュもこの種類の1つとして、同じ並び順で管理する。
type Memory struct {
	ID           string `json:"id"`
	SortOrder    int    `json:"sortOrder"`
	Title        string `json:"title"`
	Date         string `json:"date"`
	Description  string `json:"description"`
	PhotoURL     string `json:"photoUrl"`
	PhotoCaption string `json:"photoCaption"`
	// Kind はページの種類。
	Kind MemoryKind `json:"kind"`
	// Layout はコラージュの写真の並べ方（写真1枚のページでは空）。
	Layout string `json:"layout"`
	// Photos はコラージュの写真（写真1枚のページでは空）。
	Photos   []CollagePhoto `json:"photos"`
	photoKey string
}

// Message はメッセージのページ。
type Message struct {
	ID            string `json:"id"`
	SortOrder     int    `json:"sortOrder"`
	SenderName    string `json:"senderName"`
	RecipientName string `json:"recipientName"`
	// GuestID は宛先のゲスト。nilは宛先なし（全員に表示）。
	GuestID   *string `json:"guestId"`
	Content   string  `json:"content"`
	Signature string  `json:"signature"`
}

// Guest はホストが登録したゲスト（メッセージを贈る相手）。
type Guest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// JoinedUsername はゲスト用の招待コードで参加したユーザーの名前（未参加は空）。
	JoinedUsername string `json:"joinedUsername"`
	// CodeExpiresAt は有効なゲスト用招待コードの期限（なければnil）。
	CodeExpiresAt *time.Time `json:"codeExpiresAt"`
	CreatedAt     time.Time  `json:"createdAt"`
}

// GuestInput はゲストの登録・更新の入力。
type GuestInput struct {
	Name string `json:"name"`
}

// Person は参加者の公開情報。Usernameはプロジェクトでの表示名（未設定ならアカウントのユーザー名）。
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
	// AccountName はアカウントのユーザー名。
	AccountName string    `json:"accountName"`
	Role        Role      `json:"role"`
	JoinedAt    time.Time `json:"joinedAt"`
}

// Invitation は発行済みの招待コード（平文は発行時にしか返さない）。
type Invitation struct {
	ID string `json:"id"`
	// Role は参加したときのロール（viewer / host）。ホスト用は1回だけ使える。
	Role Role `json:"role"`
	// Name はホスト用のコードで招待する人の名前（参加時の表示名の初期値）。
	Name      string     `json:"name"`
	UsedAt    *time.Time `json:"usedAt"`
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

// CollageItem はコラージュに並べる写真。Photoがあれば新しい写真、なければIDの既存の写真を使う。
type CollageItem struct {
	ID    string
	Photo *Photo
}

// CollageInput はコラージュの作成・更新の入力。Photosは並べる順。
type CollageInput struct {
	Title       string
	Date        string
	Description string
	Layout      string
	Photos      []CollageItem
}

// MessageInput はメッセージの作成・更新の入力。
// GuestIDを指定した場合、宛名はゲストの名前になる（RecipientNameは使わない）。
type MessageInput struct {
	SenderName    string  `json:"senderName"`
	RecipientName string  `json:"recipientName"`
	GuestID       *string `json:"guestId"`
	Content       string  `json:"content"`
	Signature     string  `json:"signature"`
}
