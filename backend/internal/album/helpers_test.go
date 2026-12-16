package album

import (
	"net/url"
	"strings"
	"testing"
)

// parseFileURL は署名付きURLをキー・exp・sigに分解する。
func parseFileURL(t *testing.T, raw string) (string, string, string) {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(u.Path, FilePathPrefix), u.Query().Get("exp"), u.Query().Get("sig")
}
