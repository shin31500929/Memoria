package album

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shin31500929/Memoria/backend/internal/registration"
)

const albumColumns = `
	a.id::text, a.title, a.description, av.role, a.created_at,
	COALESCE((SELECT COALESCE(h.display_name, v.username) FROM album_viewers h JOIN viewers v ON v.id = h.viewer_id
	          WHERE h.album_id = a.id AND h.role = 'host' ORDER BY h.joined_at, h.id LIMIT 1), ''),
	(SELECT COUNT(*) FROM album_viewers m WHERE m.album_id = a.id),
	COALESCE(av.display_name, (SELECT me.username FROM viewers me WHERE me.id = av.viewer_id), ''),
	av.name_confirmed`

func scanAlbum(row pgx.Row) (Album, error) {
	var a Album
	err := row.Scan(&a.ID, &a.Title, &a.Description, &a.Role, &a.CreatedAt, &a.HostName, &a.MemberCount, &a.DisplayName, &a.NameConfirmed)
	return a, err
}

// List はログインユーザーが参加しているプロジェクトの一覧を返す。
func (s *Service) List(ctx context.Context, viewerID string) ([]Album, error) {
	if !validID(viewerID) {
		return []Album{}, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+albumColumns+`
		FROM album_viewers av
		JOIN albums a ON a.id = av.album_id
		WHERE av.viewer_id = $1
		ORDER BY av.joined_at DESC`, viewerID)
	if err != nil {
		return nil, fmt.Errorf("failed to list albums: %w", err)
	}
	defer rows.Close()
	albums := []Album{}
	for rows.Next() {
		a, err := scanAlbum(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan album: %w", err)
		}
		albums = append(albums, a)
	}
	return albums, rows.Err()
}

func (s *Service) getAlbum(ctx context.Context, q queryer, albumID, viewerID string) (Album, error) {
	a, err := scanAlbum(q.QueryRow(ctx, `
		SELECT `+albumColumns+`
		FROM album_viewers av
		JOIN albums a ON a.id = av.album_id
		WHERE av.album_id = $1 AND av.viewer_id = $2`, albumID, viewerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Album{}, ErrNotFound
	}
	if err != nil {
		return Album{}, fmt.Errorf("failed to get album: %w", err)
	}
	return a, nil
}

// Create はプロジェクトを作成し、作成者をホストとして登録する。
func (s *Service) Create(ctx context.Context, viewerID string, in AlbumInput) (Album, error) {
	in, err := in.clean()
	if err != nil {
		return Album{}, err
	}
	var created Album
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		// 同じユーザーの同時作成を直列化して上限を守る。
		if _, err := tx.Exec(ctx, `SELECT id FROM viewers WHERE id = $1 FOR UPDATE`, viewerID); err != nil {
			return fmt.Errorf("failed to lock viewer: %w", err)
		}
		var hosted int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM album_viewers WHERE viewer_id = $1 AND role = 'host'`, viewerID,
		).Scan(&hosted); err != nil {
			return fmt.Errorf("failed to count albums: %w", err)
		}
		if hosted >= MaxHostedAlbums {
			return ErrLimitExceeded
		}

		var albumID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO albums (title, description) VALUES ($1, $2) RETURNING id::text`,
			in.Title, in.Description,
		).Scan(&albumID); err != nil {
			return fmt.Errorf("failed to create album: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO album_viewers (album_id, viewer_id, role) VALUES ($1, $2, 'host')`,
			albumID, viewerID,
		); err != nil {
			return fmt.Errorf("failed to add host: %w", err)
		}
		created, err = s.getAlbum(ctx, tx, albumID, viewerID)
		return err
	})
	return created, err
}

// Get はプロジェクトの全ページの内容を返す。参加者のみ取得できる。
func (s *Service) Get(ctx context.Context, albumID, viewerID string) (Detail, error) {
	if !validID(albumID) || !validID(viewerID) {
		return Detail{}, ErrNotFound
	}
	a, err := s.getAlbum(ctx, s.pool, albumID, viewerID)
	if err != nil {
		return Detail{}, err
	}
	d := Detail{Album: a}
	if d.Memories, err = s.listMemories(ctx, albumID); err != nil {
		return Detail{}, err
	}
	if d.Messages, err = s.listMessages(ctx, albumID, viewerID, a.Role); err != nil {
		return Detail{}, err
	}
	if d.Bouquet, err = s.listBouquet(ctx, albumID, viewerID, a.Role); err != nil {
		return Detail{}, err
	}
	return d, nil
}

// Update はタイトルと説明を更新する（ホストのみ）。
func (s *Service) Update(ctx context.Context, albumID, viewerID string, in AlbumInput) (Album, error) {
	in, err := in.clean()
	if err != nil {
		return Album{}, err
	}
	var updated Album
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE albums SET title = $2, description = $3, updated_at = now() WHERE id = $1`,
			albumID, in.Title, in.Description,
		); err != nil {
			return fmt.Errorf("failed to update album: %w", err)
		}
		updated, err = s.getAlbum(ctx, tx, albumID, viewerID)
		return err
	})
	return updated, err
}

// Delete はプロジェクトを削除する（ホストのみ）。写真は削除ジョブで非同期に削除する。
func (s *Service) Delete(ctx context.Context, albumID, viewerID string) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT photo_key FROM memories WHERE album_id = $1
			UNION
			SELECT photo_key FROM bouquet_photos WHERE album_id = $1`, albumID)
		if err != nil {
			return fmt.Errorf("failed to list photos: %w", err)
		}
		keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("failed to list photos: %w", err)
		}
		if err := enqueueDeletion(ctx, tx, keys...); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM albums WHERE id = $1`, albumID); err != nil {
			return fmt.Errorf("failed to delete album: %w", err)
		}
		return nil
	})
}

// InvitationPreview は参加前の確認画面に表示するプロジェクトの情報。
type InvitationPreview struct {
	Title         string `json:"title"`
	HostName      string `json:"hostName"`
	AlreadyMember bool   `json:"alreadyMember"`
	// GuestName はゲスト用の招待コードの場合のゲストの名前（メンバー用は空）。
	GuestName string `json:"guestName"`
	// Role は参加したときのロール（viewer / host / guest）。
	Role Role `json:"role"`
	// SuggestedName は参加時の表示名の初期値（ゲスト・ホスト用コードの名前、なければアカウントのユーザー名）。
	SuggestedName string `json:"suggestedName"`
}

// PreviewInvitation は招待コードが指すプロジェクトのタイトルとホスト名を返す（参加はしない）。
func (s *Service) PreviewInvitation(ctx context.Context, viewerID, invitationCode string) (InvitationPreview, error) {
	code, err := registration.NormalizeInvitationCode(invitationCode)
	if err != nil {
		return InvitationPreview{}, ErrInvitationInvalid
	}
	if !validID(viewerID) {
		return InvitationPreview{}, ErrNotFound
	}
	var (
		p           InvitationPreview
		expiresAt   time.Time
		revokedAt   *time.Time
		guestViewer *string
		usedBy      *string
	)
	err = s.pool.QueryRow(ctx, `
		SELECT a.title,
		       COALESCE((SELECT COALESCE(h.display_name, v.username) FROM album_viewers h JOIN viewers v ON v.id = h.viewer_id
		                 WHERE h.album_id = a.id AND h.role = 'host' ORDER BY h.joined_at, h.id LIMIT 1), ''),
		       EXISTS (SELECT 1 FROM album_viewers m WHERE m.album_id = a.id AND m.viewer_id = $2),
		       i.expires_at, i.revoked_at, COALESCE(g.name, ''), g.viewer_id::text,
		       CASE WHEN i.guest_id IS NOT NULL THEN 'guest' ELSE i.role END, i.used_by::text,
		       COALESCE(g.name, i.name, (SELECT me.username FROM viewers me WHERE me.id = $2), '')
		FROM album_invitations i
		JOIN albums a ON a.id = i.album_id
		LEFT JOIN album_guests g ON g.id = i.guest_id
		WHERE i.code_hash = $1`,
		registration.HashInvitationCode(s.invitationSecret, code), viewerID,
	).Scan(&p.Title, &p.HostName, &p.AlreadyMember, &expiresAt, &revokedAt, &p.GuestName, &guestViewer, &p.Role, &usedBy, &p.SuggestedName)
	if errors.Is(err, pgx.ErrNoRows) {
		return InvitationPreview{}, ErrInvitationInvalid
	}
	if err != nil {
		return InvitationPreview{}, fmt.Errorf("failed to preview invitation: %w", err)
	}
	if revokedAt != nil {
		return InvitationPreview{}, ErrInvitationInvalid
	}
	if !expiresAt.After(s.now()) {
		return InvitationPreview{}, ErrInvitationExpired
	}
	// ゲスト用のコードは、すでに別の人がそのゲストとして参加していれば使えない。
	if guestViewer != nil && *guestViewer != viewerID {
		return InvitationPreview{}, ErrInvitationInvalid
	}
	// ホスト用のコードは1回だけ使える。
	if p.Role == RoleHost && usedBy != nil && *usedBy != viewerID {
		return InvitationPreview{}, ErrInvitationInvalid
	}
	return p, nil
}

// JoinResult は招待コードによる参加の結果。
type JoinResult struct {
	Album         Album `json:"album"`
	AlreadyMember bool  `json:"alreadyMember"`
}

// Join は招待コードを検証し、プロジェクトに参加する。
// ビュワー用のコードではビュワー、ホスト用のコードではホスト、ゲスト用のコードではそのゲストとして参加する。
// すでに参加している場合はロールを変えない。ただしホスト用のコードではホストに変更する。
// displayNameはこのプロジェクトでの表示名。空ならゲスト・ホスト用コードの名前（なければアカウントのユーザー名）。
// 参加済みの場合は表示名を変えない。
func (s *Service) Join(ctx context.Context, viewerID, invitationCode, displayName string) (JoinResult, error) {
	code, err := registration.NormalizeInvitationCode(invitationCode)
	if err != nil {
		return JoinResult{}, ErrInvitationInvalid
	}
	displayName, err = cleanText("displayName", displayName, false, MaxNameLength, false)
	if err != nil {
		return JoinResult{}, err
	}
	if !validID(viewerID) {
		return JoinResult{}, ErrNotFound
	}
	var result JoinResult
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		var (
			albumID   string
			expiresAt time.Time
			revokedAt *time.Time
			guestID   *string
			invID     string
			invRole   Role
			usedBy    *string
			codeName  *string
		)
		err := tx.QueryRow(ctx, `
			SELECT i.id::text, i.album_id::text, i.expires_at, i.revoked_at, i.guest_id::text, i.role, i.used_by::text,
			       COALESCE(g.name, i.name)
			FROM album_invitations i LEFT JOIN album_guests g ON g.id = i.guest_id
			WHERE i.code_hash = $1
			FOR UPDATE OF i`,
			registration.HashInvitationCode(s.invitationSecret, code),
		).Scan(&invID, &albumID, &expiresAt, &revokedAt, &guestID, &invRole, &usedBy, &codeName)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvitationInvalid
		}
		if err != nil {
			return fmt.Errorf("failed to find invitation: %w", err)
		}
		if revokedAt != nil {
			return ErrInvitationInvalid
		}
		if !expiresAt.After(s.now()) {
			return ErrInvitationExpired
		}

		newRole := RoleViewer
		if invRole == RoleHost && guestID == nil {
			if usedBy != nil && *usedBy != viewerID {
				return ErrInvitationInvalid
			}
			newRole = RoleHost
		}
		if guestID != nil {
			var linked *string
			err := tx.QueryRow(ctx, `
				SELECT viewer_id::text FROM album_guests WHERE id = $1 FOR UPDATE`, *guestID,
			).Scan(&linked)
			if err != nil {
				return fmt.Errorf("failed to find guest: %w", err)
			}
			if linked != nil && *linked != viewerID {
				return ErrInvitationInvalid
			}
			newRole = RoleGuest
		}

		// 参加時に入力した名前。空ならゲスト用・ホスト用コードの名前（ビュワーはアカウントのユーザー名）。
		name := codeName
		if displayName != "" {
			name = &displayName
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO album_viewers (album_id, viewer_id, role, display_name, name_confirmed) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (album_id, viewer_id) DO NOTHING`, albumID, viewerID, newRole, name, displayName != "")
		if err != nil {
			return fmt.Errorf("failed to join album: %w", err)
		}
		result.AlreadyMember = tag.RowsAffected() == 0
		if newRole == RoleHost {
			if err := s.promoteToHost(ctx, tx, albumID, viewerID, invID, result.AlreadyMember); err != nil {
				return err
			}
		}
		if guestID != nil && !result.AlreadyMember {
			if _, err := tx.Exec(ctx, `
				UPDATE album_guests SET viewer_id = $2 WHERE id = $1`, *guestID, viewerID); err != nil {
				return fmt.Errorf("failed to link guest: %w", err)
			}
		}
		result.Album, err = s.getAlbum(ctx, tx, albumID, viewerID)
		return err
	})
	return result, err
}

// promoteToHost はホスト用のコードで参加したユーザーをホストにし、コードを使用済みにする。
func (s *Service) promoteToHost(ctx context.Context, tx pgx.Tx, albumID, viewerID, invitationID string, existing bool) error {
	var hosts int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM album_viewers WHERE album_id = $1 AND role = 'host' AND viewer_id <> $2`,
		albumID, viewerID,
	).Scan(&hosts); err != nil {
		return fmt.Errorf("failed to count hosts: %w", err)
	}
	if hosts >= MaxHostsPerAlbum {
		return ErrLimitExceeded
	}
	if existing {
		// ビュワー・ゲストとして参加済みの場合はホストに変更する（ゲストの紐付けは外す）。
		if _, err := tx.Exec(ctx, `
			UPDATE album_viewers SET role = 'host' WHERE album_id = $1 AND viewer_id = $2`, albumID, viewerID); err != nil {
			return fmt.Errorf("failed to promote host: %w", err)
		}
		if err := unlinkGuest(ctx, tx, albumID, viewerID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE album_invitations SET used_by = $2, used_at = COALESCE(used_at, $3) WHERE id = $1`,
		invitationID, viewerID, s.now()); err != nil {
		return fmt.Errorf("failed to mark invitation used: %w", err)
	}
	return nil
}

// SetDisplayName はこのプロジェクトでの自分の表示名を設定し、設定済みにする。
func (s *Service) SetDisplayName(ctx context.Context, albumID, viewerID, displayName string) (Album, error) {
	name, err := cleanText("displayName", displayName, true, MaxNameLength, false)
	if err != nil {
		return Album{}, err
	}
	var a Album
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := role(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE album_viewers SET display_name = $3, name_confirmed = TRUE WHERE album_id = $1 AND viewer_id = $2`,
			albumID, viewerID, name); err != nil {
			return fmt.Errorf("failed to set display name: %w", err)
		}
		a, err = s.getAlbum(ctx, tx, albumID, viewerID)
		return err
	})
	return a, err
}

// Leave はプロジェクトから退出する。ホストが1人だけの場合は退出できない（削除する）。
func (s *Service) Leave(ctx context.Context, albumID, viewerID string) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		r, err := role(ctx, tx, albumID, viewerID, true)
		if err != nil {
			return err
		}
		if r == RoleHost {
			var others int
			if err := tx.QueryRow(ctx, `
				SELECT COUNT(*) FROM album_viewers WHERE album_id = $1 AND role = 'host' AND viewer_id <> $2`,
				albumID, viewerID,
			).Scan(&others); err != nil {
				return fmt.Errorf("failed to count hosts: %w", err)
			}
			if others == 0 {
				return ErrHostCannotLeave
			}
		}
		_, err = tx.Exec(ctx, `DELETE FROM album_viewers WHERE album_id = $1 AND viewer_id = $2`, albumID, viewerID)
		if err != nil {
			return fmt.Errorf("failed to leave album: %w", err)
		}
		return unlinkGuest(ctx, tx, albumID, viewerID)
	})
}

// Members は参加者の一覧を返す（ホストのみ）。
func (s *Service) Members(ctx context.Context, albumID, viewerID string) ([]Member, error) {
	if err := requireHost(ctx, s.pool, albumID, viewerID, false); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT v.id::text, v.username, COALESCE(av.display_name, v.username), av.role, av.joined_at
		FROM album_viewers av JOIN viewers v ON v.id = av.viewer_id
		WHERE av.album_id = $1
		ORDER BY (av.role = 'host') DESC, av.joined_at`, albumID)
	if err != nil {
		return nil, fmt.Errorf("failed to list members: %w", err)
	}
	defer rows.Close()
	members := []Member{}
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.AccountName, &m.Username, &m.Role, &m.JoinedAt); err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

// unlinkGuest はゲストとして参加していたユーザーとゲストの紐付けを外す（コードを再び使えるようにする）。
func unlinkGuest(ctx context.Context, tx pgx.Tx, albumID, viewerID string) error {
	if _, err := tx.Exec(ctx, `
		UPDATE album_guests SET viewer_id = NULL WHERE album_id = $1 AND viewer_id = $2`, albumID, viewerID); err != nil {
		return fmt.Errorf("failed to unlink guest: %w", err)
	}
	return nil
}

// RemoveMember はビュワー・ゲストをプロジェクトから外す（ホストのみ）。
func (s *Service) RemoveMember(ctx context.Context, albumID, viewerID, memberID string) error {
	if !validID(memberID) {
		return ErrNotFound
	}
	return s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			DELETE FROM album_viewers WHERE album_id = $1 AND viewer_id = $2 AND role IN ('viewer', 'guest')`,
			albumID, memberID)
		if err != nil {
			return fmt.Errorf("failed to remove member: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return unlinkGuest(ctx, tx, albumID, memberID)
	})
}

// CreateInvitation はビュワー用・ホスト用の招待コードを発行する（ホストのみ）。平文のコードはこの戻り値でのみ返す。
// roleはRoleViewer（既定）またはRoleHost。ホスト用のコードは1回だけ使える。
// nameはホスト用のコードで招待する人の名前（必須。参加時の表示名の初期値になる）。ビュワー用では使わない。
func (s *Service) CreateInvitation(ctx context.Context, albumID, viewerID string, r Role, name string, ttl time.Duration) (IssuedInvitation, error) {
	if r == "" {
		r = RoleViewer
	}
	if r != RoleViewer && r != RoleHost {
		return IssuedInvitation{}, &ValidationError{Field: "role", Message: "ロールが不正です"}
	}
	var codeName *string
	if r == RoleHost {
		n, err := cleanText("name", name, true, MaxNameLength, false)
		if err != nil {
			return IssuedInvitation{}, err
		}
		codeName = &n
	}
	if ttl <= 0 {
		ttl = DefaultInvitationTTL
	}
	if ttl > MaxInvitationTTL {
		return IssuedInvitation{}, &ValidationError{Field: "expiresInDays", Message: "有効期限は30日以内で指定してください"}
	}
	var issued IssuedInvitation
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		now := s.now()
		var active int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM album_invitations
			WHERE album_id = $1 AND guest_id IS NULL AND used_at IS NULL AND revoked_at IS NULL AND expires_at > $2`, albumID, now,
		).Scan(&active); err != nil {
			return fmt.Errorf("failed to count invitations: %w", err)
		}
		if active >= MaxActiveInvitations {
			return ErrLimitExceeded
		}

		code, err := registration.GenerateInvitationCode()
		if err != nil {
			return fmt.Errorf("failed to generate invitation code: %w", err)
		}
		issued.Code = code
		// 衝突はハッシュの一意制約で検出する（確率は極めて低いためクライアントの再試行に任せる）。
		return tx.QueryRow(ctx, `
			INSERT INTO album_invitations (album_id, code_hash, expires_at, created_by, role, name)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id::text, role, COALESCE(name, ''), used_at, expires_at, revoked_at, created_at`,
			albumID, registration.HashInvitationCode(s.invitationSecret, code), now.Add(ttl), viewerID, r, codeName,
		).Scan(&issued.ID, &issued.Role, &issued.Name, &issued.UsedAt, &issued.ExpiresAt, &issued.RevokedAt, &issued.CreatedAt)
	})
	return issued, err
}

// Invitations は発行済みのビュワー用・ホスト用招待コードの一覧を返す（ホストのみ）。ゲスト用はGuestsで返す。
func (s *Service) Invitations(ctx context.Context, albumID, viewerID string) ([]Invitation, error) {
	if err := requireHost(ctx, s.pool, albumID, viewerID, false); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, role, COALESCE(name, ''), used_at, expires_at, revoked_at, created_at
		FROM album_invitations WHERE album_id = $1 AND guest_id IS NULL
		ORDER BY created_at DESC LIMIT 50`, albumID)
	if err != nil {
		return nil, fmt.Errorf("failed to list invitations: %w", err)
	}
	defer rows.Close()
	list := []Invitation{}
	for rows.Next() {
		var inv Invitation
		if err := rows.Scan(&inv.ID, &inv.Role, &inv.Name, &inv.UsedAt, &inv.ExpiresAt, &inv.RevokedAt, &inv.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan invitation: %w", err)
		}
		list = append(list, inv)
	}
	return list, rows.Err()
}

// RevokeInvitation は招待コードを無効にする（ホストのみ）。
func (s *Service) RevokeInvitation(ctx context.Context, albumID, viewerID, invitationID string) error {
	if !validID(invitationID) {
		return ErrNotFound
	}
	return s.withTx(ctx, func(tx pgx.Tx) error {
		if err := requireHost(ctx, tx, albumID, viewerID, true); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE album_invitations SET revoked_at = COALESCE(revoked_at, $3)
			WHERE id = $1 AND album_id = $2`, invitationID, albumID, s.now())
		if err != nil {
			return fmt.Errorf("failed to revoke invitation: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}
