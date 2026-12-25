package configs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWebURL(t *testing.T) {
	const cn, intl = "https://www.xiaohongshu.com/explore", "https://www.rednote.com/explore"
	tests := []struct {
		name string
		file string
		want string
	}{
		{"rednote login", `{"version":2,"cookies":[{"name":"web_session","domain":".rednote.com"}]}`, intl},
		{"xiaohongshu login", `{"version":2,"cookies":[{"name":"web_session","domain":".xiaohongshu.com"}]}`, cn},
		{"other rednote cookie only", `{"version":2,"cookies":[{"name":"a1","domain":".rednote.com"}]}`, cn},
		{"lookalike domain", `{"version":2,"cookies":[{"name":"web_session","domain":".notrednote.com"}]}`, cn},
		{"invalid file", `not json`, cn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "cookies.json")
			assert.NoError(t, os.WriteFile(path, []byte(tt.file), 0600))
			t.Setenv("COOKIES_PATH", path)
			assert.Equal(t, tt.want, WebURL("/explore"))
		})
	}

	t.Run("no cookies file", func(t *testing.T) {
		t.Setenv("COOKIES_PATH", filepath.Join(t.TempDir(), "missing.json"))
		assert.Equal(t, cn, WebURL("/explore"))
	})
}
