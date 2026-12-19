package album

import (
	"context"
	"errors"
	"testing"
)

func TestGuestFlow(t *testing.T) {
	svc, pool, _ := newTestService(t)
	ctx := context.Background()
	host := createViewer(t, pool, "host")
	member := createViewer(t, pool, "member")
	guestUser := createViewer(t, pool, "guest")
	other := createViewer(t, pool, "other")

	a, err := svc.Create(ctx, host, AlbumInput{Title: "Farewell"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM albums WHERE id = $1`, a.ID) })

	// ホストはゲストを先に登録し、参加前でも宛先に選べる。
	sato, err := svc.CreateGuest(ctx, a.ID, host, GuestInput{Name: " 佐藤先生 "})
	if err != nil {
		t.Fatal(err)
	}
	if sato.Name != "佐藤先生" || sato.JoinedUsername != "" || sato.CodeExpiresAt != nil {
		t.Fatalf("unexpected guest: %+v", sato)
	}
	suzuki, err := svc.CreateGuest(ctx, a.ID, host, GuestInput{Name: "鈴木先生"})
	if err != nil {
		t.Fatal(err)
	}
	toSato, err := svc.CreateMessage(ctx, a.ID, host, MessageInput{SenderName: "A", GuestID: &sato.ID, Content: "to sato"})
	if err != nil {
		t.Fatal(err)
	}
	if toSato.RecipientName != "佐藤先生" || toSato.GuestID == nil || *toSato.GuestID != sato.ID {
		t.Fatalf("unexpected message: %+v", toSato)
	}
	if _, err := svc.CreateMessage(ctx, a.ID, host, MessageInput{SenderName: "B", GuestID: &suzuki.ID, Content: "to suzuki"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateMessage(ctx, a.ID, host, MessageInput{SenderName: "C", RecipientName: "みんな", Content: "to all"}); err != nil {
		t.Fatal(err)
	}

	// 他のプロジェクトのゲストは宛先にできない。
	b, err := svc.Create(ctx, host, AlbumInput{Title: "Other"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM albums WHERE id = $1`, b.ID) })
	var verr *ValidationError
	if _, err := svc.CreateMessage(ctx, b.ID, host, MessageInput{SenderName: "A", GuestID: &sato.ID, Content: "x"}); !errors.As(err, &verr) {
		t.Fatalf("foreign guest: %v", err)
	}

	// メンバー用のコードで入った人はすべて見られる。
	inv, err := svc.CreateInvitation(ctx, a.ID, host, "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Join(ctx, member, inv.Code, ""); err != nil {
		t.Fatal(err)
	}
	d, err := svc.Get(ctx, a.ID, member)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Messages) != 3 {
		t.Fatalf("member sees %d messages", len(d.Messages))
	}

	// ゲスト用のコードはメンバー用の一覧には出ない。
	code, err := svc.IssueGuestInvitation(ctx, a.ID, host, sato.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	invs, err := svc.Invitations(ctx, a.ID, host)
	if err != nil || len(invs) != 1 {
		t.Fatalf("invitations: %v %d", err, len(invs))
	}
	p, err := svc.PreviewInvitation(ctx, guestUser, code.Code)
	if err != nil || p.GuestName != "佐藤先生" {
		t.Fatalf("preview: %+v %v", p, err)
	}

	// ゲストには自分宛てと宛先なしのメッセージだけを返す。
	res, err := svc.Join(ctx, guestUser, code.Code, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Album.Role != RoleGuest {
		t.Fatalf("role: %v", res.Album.Role)
	}
	d, err = svc.Get(ctx, a.ID, guestUser)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Messages) != 2 || d.Messages[0].Content != "to sato" || d.Messages[1].Content != "to all" {
		t.Fatalf("guest messages: %+v", d.Messages)
	}
	// ゲストも花束に写真を追加できる。
	if _, err := svc.AddBouquetPhoto(ctx, a.ID, guestUser, testPhoto(t)); err != nil {
		t.Fatal(err)
	}

	// 同じゲストのコードを別の人は使えない。
	if _, err := svc.Join(ctx, other, code.Code, ""); !errors.Is(err, ErrInvitationInvalid) {
		t.Fatalf("second join: %v", err)
	}
	guests, err := svc.Guests(ctx, a.ID, host)
	if err != nil || len(guests) != 2 || guests[0].JoinedUsername == "" || guests[0].CodeExpiresAt == nil {
		t.Fatalf("guests: %+v %v", guests, err)
	}

	// 名前の変更はメッセージの宛名にも反映される。
	if _, err := svc.UpdateGuest(ctx, a.ID, host, sato.ID, GuestInput{Name: "佐藤さん"}); err != nil {
		t.Fatal(err)
	}
	d, _ = svc.Get(ctx, a.ID, guestUser)
	if d.Messages[0].RecipientName != "佐藤さん" {
		t.Fatalf("renamed: %+v", d.Messages[0])
	}

	// 宛先になっているゲストは削除できない。宛先を外せば削除でき、参加者からも外れる。
	if err := svc.DeleteGuest(ctx, a.ID, host, sato.ID); !errors.Is(err, ErrGuestInUse) {
		t.Fatalf("delete in use: %v", err)
	}
	if _, err := svc.UpdateMessage(ctx, a.ID, host, toSato.ID, MessageInput{SenderName: "A", RecipientName: "みんな", Content: "to sato"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteGuest(ctx, a.ID, host, sato.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, a.ID, guestUser); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted guest still member: %v", err)
	}

	// ゲストの管理はホストのみ。
	if _, err := svc.Guests(ctx, a.ID, member); !errors.Is(err, ErrForbidden) {
		t.Fatalf("guests by member: %v", err)
	}
}
