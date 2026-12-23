package album

import (
	"context"
	"errors"
	"strings"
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
	if _, err := svc.CreateInvitation(ctx, a.ID, host, RoleGuest, "", 0); !errors.As(err, &verr) {
		t.Fatalf("guest role: %v", err)
	}

	// ホスト用のコードで参加するとホストになり、編集できる。
	// ホスト用のコードには招待する人の名前が必要。
	if _, err := svc.CreateInvitation(ctx, a.ID, host, RoleHost, " ", 0); !errors.As(err, &verr) {
		t.Fatalf("host code without name: %v", err)
	}
	inv, err := svc.CreateInvitation(ctx, a.ID, host, RoleHost, "田中さん", 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err := svc.PreviewInvitation(ctx, cohost, inv.Code)
	if err != nil || p.Role != RoleHost || p.SuggestedName != "田中さん" {
		t.Fatalf("preview: %+v %v", p, err)
	}
	// 表示名を指定しなければ、コードの名前がそのプロジェクトでの表示名になる。
	res, err := svc.Join(ctx, cohost, inv.Code, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Album.Role != RoleHost || res.Album.HostName == "" || res.Album.DisplayName != "田中さん" {
		t.Fatalf("cohost album: %+v", res.Album)
	}
	// 参加直後は名前が未設定。設定すると、もう一度参加しても設定済みのまま。
	if a.NameConfirmed != true || res.Album.NameConfirmed {
		t.Fatalf("name confirmed: creator=%v cohost=%v", a.NameConfirmed, res.Album.NameConfirmed)
	}
	if _, err := svc.SetDisplayName(ctx, a.ID, cohost, " "); !errors.As(err, &verr) {
		t.Fatalf("empty display name: %v", err)
	}
	if _, err := svc.SetDisplayName(ctx, a.ID, other, "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("non-member display name: %v", err)
	}
	if named, err := svc.SetDisplayName(ctx, a.ID, cohost, " たなか "); err != nil || named.DisplayName != "たなか" || !named.NameConfirmed {
		t.Fatalf("set display name: %+v %v", named, err)
	}
	if again, err := svc.Join(ctx, cohost, inv.Code, ""); err != nil || !again.AlreadyMember || !again.Album.NameConfirmed || again.Album.DisplayName != "たなか" {
		t.Fatalf("rejoin: %+v %v", again, err)
	}
	members, err := svc.Members(ctx, a.ID, host)
	if err != nil || len(members) != 2 || members[1].Username != "たなか" || members[1].AccountName == "たなか" {
		t.Fatalf("members: %+v %v", members, err)
	}
	if _, err := svc.Update(ctx, a.ID, cohost, AlbumInput{Title: "Shared 2"}); err != nil {
		t.Fatalf("cohost update: %v", err)
	}

	// ホスト用のコードは1回だけ使える。
	if _, err := svc.Join(ctx, other, inv.Code, ""); !errors.Is(err, ErrInvitationInvalid) {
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
	vinv, err := svc.CreateInvitation(ctx, a.ID, cohost, RoleViewer, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	// ビュワーも参加時に名前を決められる。
	vres, err := svc.Join(ctx, viewer, vinv.Code, "なまえ")
	if err != nil {
		t.Fatal(err)
	}
	if vres.Album.DisplayName != "なまえ" || !vres.Album.NameConfirmed {
		t.Fatalf("viewer display name: %+v", vres.Album)
	}
	hinv, err := svc.CreateInvitation(ctx, a.ID, cohost, RoleHost, "viewer", 0)
	if err != nil {
		t.Fatal(err)
	}
	res, err = svc.Join(ctx, viewer, hinv.Code, "")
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

func TestUpdateUsername(t *testing.T) {
	svc, pool, _ := newTestService(t)
	ctx := context.Background()
	a := createViewer(t, pool, "alice")
	b := createViewer(t, pool, "bob")

	suffix, _ := newUUID()
	name := "renamed-" + suffix[:8]
	p, err := svc.UpdateUsername(ctx, a, " "+name+" ")
	if err != nil || p.Username != name {
		t.Fatalf("rename: %+v %v", p, err)
	}
	if _, err := svc.UpdateUsername(ctx, b, strings.ToUpper(name)); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("taken: %v", err)
	}
	var verr *ValidationError
	if _, err := svc.UpdateUsername(ctx, b, ""); !errors.As(err, &verr) {
		t.Fatalf("empty: %v", err)
	}
}
