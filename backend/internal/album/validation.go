package album

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// validID はUUID形式かどうかを返す。不正な形式はDBに問い合わせずNotFoundとする。
func validID(id string) bool { return uuidPattern.MatchString(id) }

// cleanText は前後の空白を除き、文字数と制御文字を検証する。multilineの場合は改行を許可する。
func cleanText(field, value string, required bool, maxLen int, multiline bool) (string, error) {
	value = strings.TrimSpace(value)
	if !utf8.ValidString(value) {
		return "", &ValidationError{Field: field, Message: "文字列が不正です"}
	}
	if required && value == "" {
		return "", &ValidationError{Field: field, Message: "入力してください"}
	}
	if utf8.RuneCountInString(value) > maxLen {
		return "", &ValidationError{Field: field, Message: "長すぎます"}
	}
	for _, r := range value {
		if multiline && (r == '\n' || r == '\r' || r == '\t') {
			continue
		}
		if unicode.IsControl(r) {
			return "", &ValidationError{Field: field, Message: "使用できない文字が含まれています"}
		}
	}
	return value, nil
}

func (in AlbumInput) clean() (AlbumInput, error) {
	var err error
	if in.Title, err = cleanText("title", in.Title, true, MaxTitleLength, false); err != nil {
		return in, err
	}
	if in.Description, err = cleanText("description", in.Description, false, MaxDescriptionLength, true); err != nil {
		return in, err
	}
	return in, nil
}

func (in MemoryInput) clean() (MemoryInput, error) {
	var err error
	if in.Title, err = cleanText("title", in.Title, true, MaxMemoryTitleLength, false); err != nil {
		return in, err
	}
	if in.Description, err = cleanText("description", in.Description, false, MaxMemoryTextLength, true); err != nil {
		return in, err
	}
	if in.PhotoCaption, err = cleanText("photoCaption", in.PhotoCaption, false, MaxCaptionLength, false); err != nil {
		return in, err
	}
	in.Date = strings.TrimSpace(in.Date)
	if _, err := time.Parse(time.DateOnly, in.Date); err != nil {
		return in, &ValidationError{Field: "date", Message: "日付はYYYY-MM-DD形式で入力してください"}
	}
	return in, nil
}

func (in CollageInput) clean() (CollageInput, error) {
	text, err := MemoryInput{Title: in.Title, Date: in.Date, Description: in.Description}.clean()
	if err != nil {
		return in, err
	}
	in.Title, in.Date, in.Description = text.Title, text.Date, text.Description
	switch in.Layout {
	case "grid", "feature", "scatter":
	default:
		return in, &ValidationError{Field: "layout", Message: "並べ方を選んでください"}
	}
	if len(in.Photos) < MinCollagePhotos || len(in.Photos) > MaxCollagePhotos {
		return in, &ValidationError{
			Field:   "photos",
			Message: fmt.Sprintf("%d〜%d枚選んでください", MinCollagePhotos, MaxCollagePhotos),
		}
	}
	seen := map[string]bool{}
	for _, item := range in.Photos {
		if item.Photo != nil {
			continue
		}
		id := strings.ToLower(item.ID)
		if !validID(id) || seen[id] {
			return in, errCollagePhotoMissing()
		}
		seen[id] = true
	}
	return in, nil
}

func (in MessageInput) clean() (MessageInput, error) {
	var err error
	if in.SenderName, err = cleanText("senderName", in.SenderName, true, MaxNameLength, false); err != nil {
		return in, err
	}
	if in.GuestID != nil && *in.GuestID == "" {
		in.GuestID = nil
	}
	if in.GuestID != nil {
		if !validID(*in.GuestID) {
			return in, &ValidationError{Field: "guestId", Message: "宛先のゲストが見つかりません"}
		}
		in.RecipientName = ""
	} else if in.RecipientName, err = cleanText("recipientName", in.RecipientName, true, MaxNameLength, false); err != nil {
		return in, err
	}
	if in.Content, err = cleanText("content", in.Content, true, MaxMessageLength, true); err != nil {
		return in, err
	}
	if in.Signature, err = cleanText("signature", in.Signature, false, MaxNameLength, false); err != nil {
		return in, err
	}
	return in, nil
}

func (in GuestInput) clean() (GuestInput, error) {
	var err error
	in.Name, err = cleanText("name", in.Name, true, MaxNameLength, false)
	return in, err
}

// photoExtension は検証済みのContent-Typeに対応する拡張子を返す。
func photoExtension(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return "jpg", true
	case "image/png":
		return "png", true
	case "image/webp":
		return "webp", true
	}
	return "", false
}
