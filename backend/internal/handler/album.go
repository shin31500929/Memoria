package handler

import (
	"errors"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shin31500929/Memoria/backend/internal/album"
	"github.com/shin31500929/Memoria/backend/internal/imaging"
	"github.com/shin31500929/Memoria/backend/internal/response"
)

const (
	codeLimitExceeded    = "LIMIT_EXCEEDED"
	codeUnsupportedPhoto = "UNSUPPORTED_PHOTO"
	codeHostCannotLeave  = "HOST_CANNOT_LEAVE"
	codeGuestInUse       = "GUEST_IN_USE"

	// maxMultipartOverhead は写真以外のフォーム項目の上限。
	maxMultipartOverhead = 64 << 10
	// maxCollageBytes はコラージュの写真の合計サイズの上限（通常はフロントが縮小して送るため十分小さい）。
	maxCollageBytes = 30 << 20
	// newCollagePhoto はphotoOrderで、新しく送信した写真の位置を表す値。
	newCollagePhoto = "new"
)

// AlbumHandler はプロジェクト関連のAPI。
type AlbumHandler struct {
	service *album.Service
	// joinLimiter は招待コードの総当たりを防ぐレート制限。
	joinLimiter RateLimiter
}

func NewAlbumHandler(service *album.Service, joinLimiter RateLimiter) *AlbumHandler {
	return &AlbumHandler{service: service, joinLimiter: joinLimiter}
}

// Register はルートを登録する。groupはRequireAuth適用済みであること。
func (h *AlbumHandler) Register(g *gin.RouterGroup) {
	g.GET("/albums", h.list)
	g.POST("/albums", h.create)
	g.POST("/albums/join", h.join)
	g.POST("/albums/join/preview", h.previewJoin)
	g.GET("/albums/:albumId", h.get)
	g.PATCH("/albums/:albumId", h.update)
	g.DELETE("/albums/:albumId", h.delete)
	g.PATCH("/albums/:albumId/membership", h.updateMembership)
	g.DELETE("/albums/:albumId/membership", h.leave)
	g.PATCH("/account", h.updateAccount)

	g.GET("/albums/:albumId/members", h.members)
	g.DELETE("/albums/:albumId/members/:memberId", h.removeMember)

	g.GET("/albums/:albumId/invitations", h.invitations)
	g.POST("/albums/:albumId/invitations", h.createInvitation)
	g.DELETE("/albums/:albumId/invitations/:invitationId", h.revokeInvitation)

	g.GET("/albums/:albumId/guests", h.guests)
	g.POST("/albums/:albumId/guests", h.createGuest)
	g.PATCH("/albums/:albumId/guests/:guestId", h.updateGuest)
	g.DELETE("/albums/:albumId/guests/:guestId", h.deleteGuest)
	g.POST("/albums/:albumId/guests/:guestId/invitation", h.issueGuestInvitation)

	g.POST("/albums/:albumId/memories", h.createMemory)
	g.PATCH("/albums/:albumId/memories/:memoryId", h.updateMemory)
	g.DELETE("/albums/:albumId/memories/:memoryId", h.deleteMemory)
	// コラージュは思い出のページの1種で、削除と並び替えはmemoriesのAPIを使う。
	g.POST("/albums/:albumId/collages", h.createCollage)
	g.PATCH("/albums/:albumId/collages/:memoryId", h.updateCollage)
	g.PUT("/albums/:albumId/memories/order", h.reorderMemories)

	g.POST("/albums/:albumId/messages", h.createMessage)
	g.PATCH("/albums/:albumId/messages/:messageId", h.updateMessage)
	g.DELETE("/albums/:albumId/messages/:messageId", h.deleteMessage)
	g.PUT("/albums/:albumId/messages/order", h.reorderMessages)

	g.POST("/albums/:albumId/bouquet", h.addBouquetPhoto)
	g.PUT("/albums/:albumId/bouquet/:photoId", h.replaceBouquetPhoto)
	g.DELETE("/albums/:albumId/bouquet/:photoId", h.deleteBouquetPhoto)
}

func (h *AlbumHandler) list(c *gin.Context) {
	albums, err := h.service.List(c.Request.Context(), ViewerID(c))
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "", gin.H{"albums": albums})
}

func (h *AlbumHandler) create(c *gin.Context) {
	var in album.AlbumInput
	if !requireJSON(c) || !bindJSON(c, &in) {
		return
	}
	a, err := h.service.Create(c.Request.Context(), ViewerID(c), in)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "Album created", gin.H{"album": a})
}

type joinRequest struct {
	InvitationCode string `json:"invitationCode"`
	// DisplayName はこのプロジェクトでの表示名（任意）。
	DisplayName string `json:"displayName"`
}

// previewJoin は参加前に、招待コードが指すプロジェクトのタイトルを返す。
// 招待コードの総当たりに使えないよう、参加と同じレート制限をかける。
func (h *AlbumHandler) previewJoin(c *gin.Context) {
	if !requireJSON(c) {
		return
	}
	if !h.joinLimiter.Allow("ip:"+c.ClientIP()) || !h.joinLimiter.Allow("viewer:"+ViewerID(c)) {
		response.ErrorWithCode(c, http.StatusTooManyRequests, codeRateLimited, "Too many requests")
		return
	}
	var req joinRequest
	if !bindJSON(c, &req) {
		return
	}
	preview, err := h.service.PreviewInvitation(c.Request.Context(), ViewerID(c), req.InvitationCode)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Invitation found", gin.H{"album": preview})
}

func (h *AlbumHandler) join(c *gin.Context) {
	if !requireJSON(c) {
		return
	}
	if !h.joinLimiter.Allow("ip:"+c.ClientIP()) || !h.joinLimiter.Allow("viewer:"+ViewerID(c)) {
		response.ErrorWithCode(c, http.StatusTooManyRequests, codeRateLimited, "Too many requests")
		return
	}
	var req joinRequest
	if !bindJSON(c, &req) {
		return
	}
	result, err := h.service.Join(c.Request.Context(), ViewerID(c), req.InvitationCode, req.DisplayName)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	status := http.StatusCreated
	if result.AlreadyMember {
		status = http.StatusOK
	}
	response.Success(c, status, "Joined album", result)
}

func (h *AlbumHandler) get(c *gin.Context) {
	d, err := h.service.Get(c.Request.Context(), c.Param("albumId"), ViewerID(c))
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "", d)
}

func (h *AlbumHandler) update(c *gin.Context) {
	var in album.AlbumInput
	if !requireJSON(c) || !bindJSON(c, &in) {
		return
	}
	a, err := h.service.Update(c.Request.Context(), c.Param("albumId"), ViewerID(c), in)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Album updated", gin.H{"album": a})
}

func (h *AlbumHandler) delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("albumId"), ViewerID(c)); err != nil {
		writeAlbumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AlbumHandler) leave(c *gin.Context) {
	if err := h.service.Leave(c.Request.Context(), c.Param("albumId"), ViewerID(c)); err != nil {
		writeAlbumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type membershipRequest struct {
	DisplayName string `json:"displayName"`
}

// updateMembership はこのプロジェクトでの自分の表示名を設定する。
func (h *AlbumHandler) updateMembership(c *gin.Context) {
	var req membershipRequest
	if !requireJSON(c) || !bindJSON(c, &req) {
		return
	}
	a, err := h.service.SetDisplayName(c.Request.Context(), c.Param("albumId"), ViewerID(c), req.DisplayName)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Display name updated", gin.H{"album": a})
}

type accountRequest struct {
	Username string `json:"username"`
}

// updateAccount はアカウントのユーザー名を変更する。
func (h *AlbumHandler) updateAccount(c *gin.Context) {
	var req accountRequest
	if !requireJSON(c) || !bindJSON(c, &req) {
		return
	}
	v, err := h.service.UpdateUsername(c.Request.Context(), ViewerID(c), req.Username)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Username updated", gin.H{"viewer": v})
}

func (h *AlbumHandler) members(c *gin.Context) {
	members, err := h.service.Members(c.Request.Context(), c.Param("albumId"), ViewerID(c))
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "", gin.H{"members": members})
}

func (h *AlbumHandler) removeMember(c *gin.Context) {
	if err := h.service.RemoveMember(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("memberId")); err != nil {
		writeAlbumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AlbumHandler) invitations(c *gin.Context) {
	list, err := h.service.Invitations(c.Request.Context(), c.Param("albumId"), ViewerID(c))
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "", gin.H{"invitations": list})
}

type createInvitationRequest struct {
	ExpiresInDays int `json:"expiresInDays"`
	// Role は参加したときのロール（viewer / host）。省略時はviewer。
	Role album.Role `json:"role"`
	// Name はホスト用のコードで招待する人の名前（ホスト用では必須）。
	Name string `json:"name"`
}

func (h *AlbumHandler) createInvitation(c *gin.Context) {
	var req createInvitationRequest
	if !requireJSON(c) || !bindJSON(c, &req) {
		return
	}
	if req.ExpiresInDays < 0 {
		response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "expiresInDays must be positive")
		return
	}
	inv, err := h.service.CreateInvitation(c.Request.Context(), c.Param("albumId"), ViewerID(c), req.Role, req.Name,
		time.Duration(req.ExpiresInDays)*24*time.Hour)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "Invitation created", gin.H{"invitation": inv})
}

func (h *AlbumHandler) revokeInvitation(c *gin.Context) {
	if err := h.service.RevokeInvitation(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("invitationId")); err != nil {
		writeAlbumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AlbumHandler) guests(c *gin.Context) {
	list, err := h.service.Guests(c.Request.Context(), c.Param("albumId"), ViewerID(c))
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "", gin.H{"guests": list})
}

func (h *AlbumHandler) createGuest(c *gin.Context) {
	var in album.GuestInput
	if !requireJSON(c) || !bindJSON(c, &in) {
		return
	}
	g, err := h.service.CreateGuest(c.Request.Context(), c.Param("albumId"), ViewerID(c), in)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "Guest created", gin.H{"guest": g})
}

func (h *AlbumHandler) updateGuest(c *gin.Context) {
	var in album.GuestInput
	if !requireJSON(c) || !bindJSON(c, &in) {
		return
	}
	g, err := h.service.UpdateGuest(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("guestId"), in)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Guest updated", gin.H{"guest": g})
}

func (h *AlbumHandler) deleteGuest(c *gin.Context) {
	if err := h.service.DeleteGuest(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("guestId")); err != nil {
		writeAlbumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AlbumHandler) issueGuestInvitation(c *gin.Context) {
	var req createInvitationRequest
	if !requireJSON(c) || !bindJSON(c, &req) {
		return
	}
	if req.ExpiresInDays < 0 {
		response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "expiresInDays must be positive")
		return
	}
	code, err := h.service.IssueGuestInvitation(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("guestId"),
		time.Duration(req.ExpiresInDays)*24*time.Hour)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "Guest invitation created", gin.H{"invitation": code})
}

// readPhoto はmultipartの写真を読み込み、形式とサイズを検証して保存用に縮小・圧縮する。
// required=falseで写真が送信されていない場合は(nil, true)を返す。
func readPhoto(c *gin.Context, required bool, limits imaging.Limits) (*album.Photo, bool) {
	file, _, err := c.Request.FormFile("photo")
	if errors.Is(err, http.ErrMissingFile) && !required {
		return nil, true
	}
	if err != nil {
		response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "photo is required")
		return nil, false
	}
	return processPhoto(c, file, limits)
}

// processPhoto は送信された1枚の写真を読み込んで検証し、保存用に縮小・圧縮する。fileは閉じる。
func processPhoto(c *gin.Context, file multipart.File, limits imaging.Limits) (*album.Photo, bool) {
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, album.MaxPhotoBytes+1))
	if err != nil {
		response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "Failed to read photo")
		return nil, false
	}
	if len(data) > album.MaxPhotoBytes {
		response.ErrorWithCode(c, http.StatusRequestEntityTooLarge, codeUnsupportedPhoto, "Photo must be 10MB or smaller")
		return nil, false
	}
	// クライアントが申告したContent-Typeは信用せず、内容から判定する。
	res, err := imaging.Process(data, limits)
	if errors.Is(err, imaging.ErrUnsupported) {
		response.ErrorWithCode(c, http.StatusBadRequest, codeUnsupportedPhoto, "Photo must be a readable JPEG, PNG or WebP image")
		return nil, false
	}
	if err != nil {
		log.Printf("process photo: %v", err)
		response.Error(c, http.StatusInternalServerError, "Failed to process photo")
		return nil, false
	}
	return &album.Photo{Data: res.Data, ContentType: res.ContentType}, true
}

// limitMultipart はmultipartのリクエストボディの大きさを制限する。
func limitMultipart(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, album.MaxPhotoBytes+maxMultipartOverhead)
}

func memoryInput(c *gin.Context) album.MemoryInput {
	return album.MemoryInput{
		Title:        c.PostForm("title"),
		Date:         c.PostForm("date"),
		Description:  c.PostForm("description"),
		PhotoCaption: c.PostForm("photoCaption"),
	}
}

func (h *AlbumHandler) createMemory(c *gin.Context) {
	limitMultipart(c)
	photo, ok := readPhoto(c, true, imaging.MemoryLimits)
	if !ok {
		return
	}
	m, err := h.service.CreateMemory(c.Request.Context(), c.Param("albumId"), ViewerID(c), memoryInput(c), *photo)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "Memory created", gin.H{"memory": m})
}

func (h *AlbumHandler) updateMemory(c *gin.Context) {
	limitMultipart(c)
	photo, ok := readPhoto(c, false, imaging.MemoryLimits)
	if !ok {
		return
	}
	m, err := h.service.UpdateMemory(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("memoryId"), memoryInput(c), photo)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Memory updated", gin.H{"memory": m})
}

// collageInput はコラージュのフォームを読み込む。
// photoOrderは並べる順に、既存の写真のIDか "new" を繰り返す。"new" にはphotosのファイルを先頭から割り当てる。
func collageInput(c *gin.Context) (album.CollageInput, bool) {
	var in album.CollageInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxCollageBytes+maxMultipartOverhead)
	form, err := c.MultipartForm()
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			response.ErrorWithCode(c, http.StatusRequestEntityTooLarge, codeUnsupportedPhoto, "Photos must be 30MB or smaller in total")
		} else {
			response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "Invalid form")
		}
		return in, false
	}
	order, files := form.Value["photoOrder"], form.File["photos"]
	added := 0
	for _, v := range order {
		if v == newCollagePhoto {
			added++
		}
	}
	if added != len(files) || len(order) > album.MaxCollagePhotos {
		response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "photoOrder does not match photos")
		return in, false
	}
	in = album.CollageInput{
		Title:       c.PostForm("title"),
		Date:        c.PostForm("date"),
		Description: c.PostForm("description"),
		Layout:      c.PostForm("layout"),
	}
	for _, v := range order {
		if v != newCollagePhoto {
			in.Photos = append(in.Photos, album.CollageItem{ID: v})
			continue
		}
		file, err := files[0].Open()
		files = files[1:]
		if err != nil {
			response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "Failed to read photo")
			return in, false
		}
		photo, ok := processPhoto(c, file, imaging.CollageLimits)
		if !ok {
			return in, false
		}
		in.Photos = append(in.Photos, album.CollageItem{Photo: photo})
	}
	return in, true
}

func (h *AlbumHandler) createCollage(c *gin.Context) {
	in, ok := collageInput(c)
	if !ok {
		return
	}
	m, err := h.service.CreateCollage(c.Request.Context(), c.Param("albumId"), ViewerID(c), in)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "Collage created", gin.H{"memory": m})
}

func (h *AlbumHandler) updateCollage(c *gin.Context) {
	in, ok := collageInput(c)
	if !ok {
		return
	}
	m, err := h.service.UpdateCollage(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("memoryId"), in)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Collage updated", gin.H{"memory": m})
}

func (h *AlbumHandler) deleteMemory(c *gin.Context) {
	if err := h.service.DeleteMemory(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("memoryId")); err != nil {
		writeAlbumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type orderRequest struct {
	IDs []string `json:"ids"`
}

func (h *AlbumHandler) reorderMemories(c *gin.Context) {
	var req orderRequest
	if !requireJSON(c) || !bindJSON(c, &req) {
		return
	}
	if err := h.service.ReorderMemories(c.Request.Context(), c.Param("albumId"), ViewerID(c), req.IDs); err != nil {
		writeAlbumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AlbumHandler) createMessage(c *gin.Context) {
	var in album.MessageInput
	if !requireJSON(c) || !bindJSON(c, &in) {
		return
	}
	m, err := h.service.CreateMessage(c.Request.Context(), c.Param("albumId"), ViewerID(c), in)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "Message created", gin.H{"message": m})
}

func (h *AlbumHandler) updateMessage(c *gin.Context) {
	var in album.MessageInput
	if !requireJSON(c) || !bindJSON(c, &in) {
		return
	}
	m, err := h.service.UpdateMessage(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("messageId"), in)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Message updated", gin.H{"message": m})
}

func (h *AlbumHandler) deleteMessage(c *gin.Context) {
	if err := h.service.DeleteMessage(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("messageId")); err != nil {
		writeAlbumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AlbumHandler) reorderMessages(c *gin.Context) {
	var req orderRequest
	if !requireJSON(c) || !bindJSON(c, &req) {
		return
	}
	if err := h.service.ReorderMessages(c.Request.Context(), c.Param("albumId"), ViewerID(c), req.IDs); err != nil {
		writeAlbumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AlbumHandler) addBouquetPhoto(c *gin.Context) {
	limitMultipart(c)
	photo, ok := readPhoto(c, true, imaging.BouquetLimits)
	if !ok {
		return
	}
	p, err := h.service.AddBouquetPhoto(c.Request.Context(), c.Param("albumId"), ViewerID(c), *photo)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "Photo added", gin.H{"photo": p})
}

func (h *AlbumHandler) replaceBouquetPhoto(c *gin.Context) {
	limitMultipart(c)
	photo, ok := readPhoto(c, true, imaging.BouquetLimits)
	if !ok {
		return
	}
	p, err := h.service.ReplaceBouquetPhoto(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("photoId"), *photo)
	if err != nil {
		writeAlbumError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Photo replaced", gin.H{"photo": p})
}

func (h *AlbumHandler) deleteBouquetPhoto(c *gin.Context) {
	if err := h.service.DeleteBouquetPhoto(c.Request.Context(), c.Param("albumId"), ViewerID(c), c.Param("photoId")); err != nil {
		writeAlbumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ServeFile は署名付きURLの写真を配信する。
// GET /api/v1/files/*key
func (h *AlbumHandler) ServeFile(c *gin.Context) {
	key := c.Param("key")
	if len(key) > 0 && key[0] == '/' {
		key = key[1:]
	}
	obj, err := h.service.OpenPhoto(c.Request.Context(), key, c.Query("exp"), c.Query("sig"))
	if errors.Is(err, album.ErrNotFound) {
		c.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("files: failed to open photo: %v", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	defer func() { _ = obj.Body.Close() }()

	// オブジェクトは作成後に変更しない（差し替え時は新しいキーになる）ためキャッシュできる。
	c.Header("Cache-Control", "private, max-age=3600, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
	if obj.Size > 0 {
		c.Header("Content-Length", strconv.FormatInt(obj.Size, 10))
	}
	contentType := obj.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.DataFromReader(http.StatusOK, obj.Size, contentType, obj.Body, nil)
}

func writeAlbumError(c *gin.Context, err error) {
	var verr *album.ValidationError
	switch {
	case errors.As(err, &verr):
		c.JSON(http.StatusBadRequest, response.Response{
			Status:  "error",
			Code:    codeValidationError,
			Message: verr.Message,
			Data:    gin.H{"field": verr.Field},
		})
	case errors.Is(err, album.ErrNotFound):
		response.ErrorWithCode(c, http.StatusNotFound, codeNotFound, "Not found")
	case errors.Is(err, album.ErrForbidden):
		response.ErrorWithCode(c, http.StatusForbidden, codeForbidden, "Only the host can do this")
	case errors.Is(err, album.ErrLimitExceeded):
		response.ErrorWithCode(c, http.StatusConflict, codeLimitExceeded, "Limit exceeded")
	case errors.Is(err, album.ErrInvitationInvalid):
		response.ErrorWithCode(c, http.StatusUnprocessableEntity, codeInvitationInvalid, "Invitation code is invalid")
	case errors.Is(err, album.ErrInvitationExpired):
		response.ErrorWithCode(c, http.StatusUnprocessableEntity, codeInvitationExpired, "Invitation code has expired")
	case errors.Is(err, album.ErrHostCannotLeave):
		response.ErrorWithCode(c, http.StatusConflict, codeHostCannotLeave, "The host cannot leave the album")
	case errors.Is(err, album.ErrUsernameTaken):
		response.ErrorWithCode(c, http.StatusConflict, codeUsernameTaken, "Username is already taken")
	case errors.Is(err, album.ErrGuestInUse):
		response.ErrorWithCode(c, http.StatusConflict, codeGuestInUse, "The guest is a message recipient")
	case errors.Is(err, album.ErrInvalidOrder):
		response.ErrorWithCode(c, http.StatusBadRequest, codeValidationError, "Order must include every item exactly once")
	case errors.Is(err, album.ErrUnsupportedPhoto):
		response.ErrorWithCode(c, http.StatusBadRequest, codeUnsupportedPhoto, "Photo must be JPEG, PNG or WebP")
	default:
		log.Printf("album: request failed: %v", err)
		response.ErrorWithCode(c, http.StatusInternalServerError, codeInternalError, "Internal server error")
	}
}
