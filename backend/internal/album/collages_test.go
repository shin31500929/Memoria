package album

import (
	"context"
	"errors"
	"testing"
)

func TestCollageFlow(t *testing.T) {
	svc, pool, _ := newTestService(t)
	ctx := context.Background()
	host := createViewer(t, pool, "host")
	viewer := createViewer(t, pool, "viewer")
	a, err := svc.Create(ctx, host, AlbumInput{Title: "Collage"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM albums WHERE id = $1`, a.ID) })
	inv, err := svc.CreateInvitation(ctx, a.ID, host, "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Join(ctx, viewer, inv.Code, ""); err != nil {
		t.Fatal(err)
	}

	added := func() CollageItem { p := testPhoto(t); return CollageItem{Photo: &p} }
	input := func(items ...CollageItem) CollageInput {
		return CollageInput{Title: "夏の日", Date: "2026-08-01", Layout: "grid", Photos: items}
	}

	// 枚数と並べ方を検証し、ホスト以外は作成できない。
	var verr *ValidationError
	if _, err := svc.CreateCollage(ctx, a.ID, host, input(added())); !errors.As(err, &verr) || verr.Field != "photos" {
		t.Fatalf("one photo: %v", err)
	}
	bad := input(added(), added())
	bad.Layout = "unknown"
	if _, err := svc.CreateCollage(ctx, a.ID, host, bad); !errors.As(err, &verr) || verr.Field != "layout" {
		t.Fatalf("unknown layout: %v", err)
	}
	if _, err := svc.CreateCollage(ctx, a.ID, viewer, input(added(), added())); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer created collage: %v", err)
	}

	// 写真1枚のページと同じ並び順に入る。
	single, err := svc.CreateMemory(ctx, a.ID, host, MemoryInput{Title: "single", Date: "2026-04-01"}, testPhoto(t))
	if err != nil {
		t.Fatal(err)
	}
	c, err := svc.CreateCollage(ctx, a.ID, host, input(added(), added(), added()))
	if err != nil {
		t.Fatal(err)
	}
	if c.Kind != MemoryKindCollage || c.Layout != "grid" || len(c.Photos) != 3 || c.PhotoURL != "" || c.SortOrder != 1 {
		t.Fatalf("unexpected collage: %+v", c)
	}
	if err := svc.ReorderMemories(ctx, a.ID, host, []string{c.ID, single.ID}); err != nil {
		t.Fatal(err)
	}

	// 1枚を外し、残りを入れ替え、間に新しい写真を入れる。
	p := c.Photos
	in := input(CollageItem{ID: p[2].ID}, added(), CollageItem{ID: p[0].ID})
	in.Layout = "scatter"
	u, err := svc.UpdateCollage(ctx, a.ID, host, c.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if u.Layout != "scatter" || len(u.Photos) != 3 || u.Photos[0].ID != p[2].ID || u.Photos[2].ID != p[0].ID {
		t.Fatalf("unexpected update: %+v", u)
	}
	removed, _, _ := parseFileURL(t, p[1].PhotoURL)
	if !deletionQueued(t, svc, removed) {
		t.Fatal("removed photo was not queued for deletion")
	}

	// 外した写真、別の種類のページは指定できず、失敗しても内容は変わらない。
	if _, err := svc.UpdateCollage(ctx, a.ID, host, c.ID, input(CollageItem{ID: p[1].ID}, CollageItem{ID: p[0].ID})); !errors.As(err, &verr) {
		t.Fatalf("removed photo: %v", err)
	}
	if _, err := svc.UpdateCollage(ctx, a.ID, host, single.ID, input(added(), added())); !errors.Is(err, ErrNotFound) {
		t.Fatalf("collage update on single page: %v", err)
	}
	if _, err := svc.UpdateMemory(ctx, a.ID, host, c.ID, MemoryInput{Title: "x", Date: "2026-04-01"}, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("memory update on collage: %v", err)
	}

	d, err := svc.Get(ctx, a.ID, viewer)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Memories) != 2 || d.Memories[0].ID != c.ID || len(d.Memories[0].Photos) != 3 ||
		d.Memories[1].Photos == nil || len(d.Memories[1].Photos) != 0 {
		t.Fatalf("unexpected detail: %+v", d.Memories)
	}

	// ページを削除すると、すべての写真が削除待ちになる。
	if err := svc.DeleteMemory(ctx, a.ID, host, c.ID); err != nil {
		t.Fatal(err)
	}
	for _, photo := range u.Photos {
		if key, _, _ := parseFileURL(t, photo.PhotoURL); !deletionQueued(t, svc, key) {
			t.Fatalf("photo %s was not queued for deletion", key)
		}
	}

	// プロジェクトの削除でも同じ。
	c2, err := svc.CreateCollage(ctx, a.ID, host, input(added(), added()))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, a.ID, host); err != nil {
		t.Fatal(err)
	}
	for _, photo := range c2.Photos {
		if key, _, _ := parseFileURL(t, photo.PhotoURL); !deletionQueued(t, svc, key) {
			t.Fatalf("photo %s was not queued for deletion", key)
		}
	}
}

func deletionQueued(t *testing.T, svc *Service, key string) bool {
	t.Helper()
	var ok bool
	if err := svc.pool.QueryRow(context.Background(), `
		SELECT EXISTS (SELECT 1 FROM r2_deletion_jobs WHERE object_key = $1)`, key).Scan(&ok); err != nil {
		t.Fatal(err)
	}
	return ok
}
