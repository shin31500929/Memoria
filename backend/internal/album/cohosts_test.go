package album

import (
	"context"
	"errors"
	"testing"
)

func TestCoHostFlow(t *testing.T) {
	svc, pool, _ := newTestService(t)
	ctx := context.Background()
	host := createViewer(t, pool, "host")
	cohost := createViewer(t, pool, "cohost")
	viewer := createViewer(t, pool, "viewer")
	other := createViewer(t, pool, "other")

	a, err := svc.Create(ctx, host, AlbumInput{Title: "Shared"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM albums WHERE id = $1`, a.ID) })

	// ロールの指定が不正なら検証エラー。
	var verr *ValidationError
	if _, err := svc.CreateInvitation(ctx, a.ID, host, RoleGuest, 0); !errors.As(err, &verr) {
		t.Fatalf("guest role: %v", err)
	}

	// ホスト用のコードで参加するとホストになり、編集できる。
	inv, err := svc.CreateInvitation(ctx, a.ID, host, RoleHost, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err := svc.PreviewInvitation(ctx, cohost, inv.Code)
	if err != nil || p.Role != RoleHost {
		t.Fatalf("preview: %+v %v", p, err)
	}
	res, err := svc.Join(ctx, cohost, inv.Code)
	if err != nil {
		t.Fatal(err)
	}
	if res.Album.Role != RoleHost || res.Album.HostName == "" {
		t.Fatalf("cohost album: %+v", res.Album)
	}
	if _, err := svc.Update(ctx, a.ID, cohost, AlbumInput{Title: "Shared 2"}); err != nil {
		t.Fatalf("cohost update: %v", err)
	}

	// ホスト用のコードは1回だけ使える。
	if _, err := svc.Join(ctx, other, inv.Code); !errors.Is(err, ErrInvitationInvalid) {
		t.Fatalf("reuse: %v", err)
	}
	if _, err := svc.PreviewInvitation(ctx, other, inv.Code); !errors.Is(err, ErrInvitationInvalid) {
		t.Fatalf("preview reuse: %v", err)
	}
	invs, err := svc.Invitations(ctx, a.ID, cohost)
	if err != nil || len(invs) != 1 || invs[0].Role != RoleHost || invs[0].UsedAt == nil {
		t.Fatalf("invitations: %+v %v", invs, err)
	}

	// ビュワーとして参加済みの人はホスト用のコードでホストになる。
	vinv, err := svc.CreateInvitation(ctx, a.ID, cohost, RoleViewer, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Join(ctx, viewer, vinv.Code); err != nil {
		t.Fatal(err)
	}
	hinv, err := svc.CreateInvitation(ctx, a.ID, cohost, RoleHost, 0)
	if err != nil {
		t.Fatal(err)
	}
	res, err = svc.Join(ctx, viewer, hinv.Code)
	if err != nil || res.Album.Role != RoleHost {
		t.Fatalf("promote: %+v %v", res, err)
	}

	// ホストが複数いれば退出できる。最後の1人は退出できない。
	if err := svc.Leave(ctx, a.ID, cohost); err != nil {
		t.Fatalf("cohost leave: %v", err)
	}
	if err := svc.Leave(ctx, a.ID, viewer); err != nil {
		t.Fatalf("second leave: %v", err)
	}
	if err := svc.Leave(ctx, a.ID, host); !errors.Is(err, ErrHostCannotLeave) {
		t.Fatalf("last host leave: %v", err)
	}
	list, err := svc.List(ctx, host)
	if err != nil || len(list) == 0 {
		t.Fatalf("list: %v", err)
	}
}
