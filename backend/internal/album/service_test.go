package album

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shin31500929/Memoria/backend/internal/storage"
)

// 実際のDBを使用する。MEMORIA_TEST_DATABASE_URL にマイグレーション済みのテスト用DBを指定した場合のみ実行する。
func newTestService(t *testing.T) (*Service, *pgxpool.Pool, *storage.Local) {
	t.Helper()
	dsn := os.Getenv("MEMORIA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MEMORIA_TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	st, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	secret := bytes.Repeat([]byte("s"), 32)
	return NewService(pool, st, NewURLSigner(secret), secret), pool, st
}

func createViewer(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	ctx := context.Background()
	suffix, _ := newUUID()
	var id string
	if err := pool.QueryRow(ctx, `INSERT INTO viewers (username) VALUES ($1) RETURNING id::text`,
		name+"-"+suffix[:8]).Scan(&id); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM viewers WHERE id = $1`, id) })
	return id
}

func testPhoto(t *testing.T) Photo {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return Photo{Data: buf.Bytes(), ContentType: "image/png"}
}

func TestHostViewerFlow(t *testing.T) {
	svc, pool, st := newTestService(t)
	ctx := context.Background()
	host := createViewer(t, pool, "host")
	viewer := createViewer(t, pool, "viewer")
	outsider := createViewer(t, pool, "outsider")

	// 誰でもプロジェクトを作成でき、作成者がホストになる。
	a, err := svc.Create(ctx, host, AlbumInput{Title: "  Our Memories ", Description: "desc"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM albums WHERE id = $1`, a.ID) })
	if a.Role != RoleHost || a.Title != "Our Memories" || a.MemberCount != 1 {
		t.Fatalf("unexpected album: %+v", a)
	}

	// 未参加のユーザーには存在を開示しない。
	if _, err := svc.Get(ctx, a.ID, viewer); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get by non-member: %v", err)
	}

	// ホストが招待コードを発行し、ビュワーが参加する。
	inv, err := svc.CreateInvitation(ctx, a.ID, host, "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateInvitation(ctx, a.ID, viewer, "", "", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("invitation by non-member: %v", err)
	}
	joined, err := svc.Join(ctx, viewer, inv.Code, "")
	if err != nil {
		t.Fatal(err)
	}
	if joined.AlreadyMember || joined.Album.Role != RoleViewer || joined.Album.HostName == "" {
		t.Fatalf("unexpected join result: %+v", joined)
	}
	again, err := svc.Join(ctx, viewer, inv.Code, "")
	if err != nil || !again.AlreadyMember {
		t.Fatalf("second join: %+v %v", again, err)
	}
	if _, err := svc.Join(ctx, outsider, "ABCD2345", ""); !errors.Is(err, ErrInvitationInvalid) {
		t.Fatalf("join with unknown code: %v", err)
	}

	// ビュワーは編集できない。
	if _, err := svc.CreateMemory(ctx, a.ID, viewer, MemoryInput{Title: "x", Date: "2026-04-01"}, testPhoto(t)); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer created memory: %v", err)
	}
	if _, err := svc.CreateMessage(ctx, a.ID, viewer, MessageInput{SenderName: "a", RecipientName: "b", Content: "c"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer created message: %v", err)
	}
	if err := svc.Delete(ctx, a.ID, viewer); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer deleted album: %v", err)
	}

	// ホストは写真とテキストを設定できる。
	m1, err := svc.CreateMemory(ctx, a.ID, host, MemoryInput{Title: "Our Beginning", Date: "2026-04-01", Description: "line1\nline2"}, testPhoto(t))
	if err != nil {
		t.Fatal(err)
	}
	m2, err := svc.CreateMemory(ctx, a.ID, host, MemoryInput{Title: "Second", Date: "2026-08-01"}, testPhoto(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ReorderMemories(ctx, a.ID, host, []string{m2.ID, m1.ID}); err != nil {
		t.Fatal(err)
	}
	if err := svc.ReorderMemories(ctx, a.ID, host, []string{m2.ID}); !errors.Is(err, ErrInvalidOrder) {
		t.Fatalf("partial reorder: %v", err)
	}
	if _, err := svc.CreateMessage(ctx, a.ID, host, MessageInput{SenderName: "Shin", RecipientName: "Everyone", Content: "Thanks"}); err != nil {
		t.Fatal(err)
	}

	// ホスト・ビュワーともに花束の写真を追加できる。
	hp, err := svc.AddBouquetPhoto(ctx, a.ID, host, testPhoto(t))
	if err != nil {
		t.Fatal(err)
	}
	vp, err := svc.AddBouquetPhoto(ctx, a.ID, viewer, testPhoto(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddBouquetPhoto(ctx, a.ID, outsider, testPhoto(t)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outsider added bouquet photo: %v", err)
	}
	// ビュワーは他人の写真を削除できない。
	if err := svc.DeleteBouquetPhoto(ctx, a.ID, viewer, hp.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer deleted host photo: %v", err)
	}

	d, err := svc.Get(ctx, a.ID, viewer)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Memories) != 2 || d.Memories[0].ID != m2.ID || len(d.Messages) != 1 || len(d.Bouquet) != 2 {
		t.Fatalf("unexpected detail: %+v", d)
	}
	if d.Bouquet[0].CanDelete || !d.Bouquet[1].CanDelete {
		t.Fatalf("unexpected canDelete: %+v", d.Bouquet)
	}

	// 署名付きURLで写真を取得できる。改ざんしたURLは拒否する。
	key, exp, sig := parseFileURL(t, d.Bouquet[1].PhotoURL)
	obj, err := svc.OpenPhoto(ctx, key, exp, sig)
	if err != nil {
		t.Fatal(err)
	}
	_ = obj.Body.Close()
	if _, err := svc.OpenPhoto(ctx, key, exp, sig+"x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tampered signature accepted: %v", err)
	}

	// 自分の写真は差し替えられる。IDは変わらず、写真だけが新しくなる。
	rp, err := svc.ReplaceBouquetPhoto(ctx, a.ID, viewer, vp.ID, testPhoto(t))
	if err != nil {
		t.Fatal(err)
	}
	newKey, newExp, newSig := parseFileURL(t, rp.PhotoURL)
	if rp.ID != vp.ID || !rp.CreatedAt.Equal(vp.CreatedAt) || newKey == key {
		t.Fatalf("unexpected replaced photo: %+v", rp)
	}
	obj, err = svc.OpenPhoto(ctx, newKey, newExp, newSig)
	if err != nil {
		t.Fatal(err)
	}
	_ = obj.Body.Close()
	var queued int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM r2_deletion_jobs WHERE object_key = $1`, key).Scan(&queued); err != nil || queued != 1 {
		t.Fatalf("old photo not queued for deletion: %d %v", queued, err)
	}
	// 他人の写真はホストでも差し替えられず、参加者以外は写真の有無も分からない。
	if _, err := svc.ReplaceBouquetPhoto(ctx, a.ID, viewer, hp.ID, testPhoto(t)); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer replaced host photo: %v", err)
	}
	if _, err := svc.ReplaceBouquetPhoto(ctx, a.ID, host, vp.ID, testPhoto(t)); !errors.Is(err, ErrForbidden) {
		t.Fatalf("host replaced viewer photo: %v", err)
	}
	if _, err := svc.ReplaceBouquetPhoto(ctx, a.ID, outsider, vp.ID, testPhoto(t)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outsider replaced photo: %v", err)
	}

	if err := svc.DeleteBouquetPhoto(ctx, a.ID, viewer, vp.ID); err != nil {
		t.Fatal(err)
	}

	// ホストは退出できず、ビュワーは退出できる。
	if err := svc.Leave(ctx, a.ID, host); !errors.Is(err, ErrHostCannotLeave) {
		t.Fatalf("host left: %v", err)
	}

	// 招待コードを無効にすると参加できない。
	if err := svc.RevokeInvitation(ctx, a.ID, host, inv.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Join(ctx, outsider, inv.Code, ""); !errors.Is(err, ErrInvitationInvalid) {
		t.Fatalf("join with revoked code: %v", err)
	}

	// プロジェクトを削除すると写真の削除ジョブが登録され、Workerがストレージから削除する。
	if err := svc.Delete(ctx, a.ID, host); err != nil {
		t.Fatal(err)
	}
	worker := NewDeletionWorker(pool, st)
	if _, err := worker.ProcessOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Get(ctx, key); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("photo was not deleted: %v", err)
	}
}

func TestJoinExpiredInvitation(t *testing.T) {
	svc, pool, _ := newTestService(t)
	ctx := context.Background()
	host := createViewer(t, pool, "host")
	viewer := createViewer(t, pool, "viewer")
	a, err := svc.Create(ctx, host, AlbumInput{Title: "t"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM albums WHERE id = $1`, a.ID) })
	inv, err := svc.CreateInvitation(ctx, a.ID, host, "", "", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	svc.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if _, err := svc.Join(ctx, viewer, inv.Code, ""); !errors.Is(err, ErrInvitationExpired) {
		t.Fatalf("join with expired code: %v", err)
	}
}

func TestPreviewInvitation(t *testing.T) {
	svc, pool, _ := newTestService(t)
	ctx := context.Background()
	host := createViewer(t, pool, "host")
	viewer := createViewer(t, pool, "viewer")
	a, err := svc.Create(ctx, host, AlbumInput{Title: "卒業アルバム"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM albums WHERE id = $1`, a.ID) })
	inv, err := svc.CreateInvitation(ctx, a.ID, host, "", "", time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	p, err := svc.PreviewInvitation(ctx, viewer, inv.Code)
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "卒業アルバム" || p.HostName == "" || p.AlreadyMember {
		t.Fatalf("unexpected preview: %+v", p)
	}
	// プレビューでは参加しない。
	if _, err := svc.Get(ctx, a.ID, viewer); !errors.Is(err, ErrNotFound) {
		t.Fatalf("preview must not join: %v", err)
	}
	if p, err := svc.PreviewInvitation(ctx, host, inv.Code); err != nil || !p.AlreadyMember {
		t.Fatalf("host preview: %+v %v", p, err)
	}
	if _, err := svc.PreviewInvitation(ctx, viewer, "ZZZZZZZZ"); !errors.Is(err, ErrInvitationInvalid) {
		t.Fatalf("unknown code: %v", err)
	}
	svc.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if _, err := svc.PreviewInvitation(ctx, viewer, inv.Code); !errors.Is(err, ErrInvitationExpired) {
		t.Fatalf("expired code: %v", err)
	}
}

func TestValidationErrors(t *testing.T) {
	svc, pool, _ := newTestService(t)
	host := createViewer(t, pool, "host")
	var verr *ValidationError
	if _, err := svc.Create(context.Background(), host, AlbumInput{Title: "   "}); !errors.As(err, &verr) || verr.Field != "title" {
		t.Fatalf("empty title: %v", err)
	}
}
