package configs

import (
	"encoding/json"
	"strings"

	"github.com/xpzouying/xiaohongshu-mcp/cookies"
)

// Logins made from an overseas IP are stored under rednote.com, and are not
// valid on xiaohongshu.com, so pages must be opened on the matching site.
const (
	hostCN   = "www.xiaohongshu.com"
	hostIntl = "www.rednote.com"
)

// WebURL returns the full URL of path, which must start with "/", on the site
// that the saved login belongs to.
func WebURL(path string) string {
	data, err := cookies.NewLoadCookie(cookies.GetCookiesFilePath()).LoadCookies()
	if err == nil && loggedInOnRednote(data) {
		return "https://" + hostIntl + path
	}
	return "https://" + hostCN + path
}

func loggedInOnRednote(data []byte) bool {
	var saved []struct {
		Name   string `json:"name"`
		Domain string `json:"domain"`
	}
	if json.Unmarshal(data, &saved) != nil {
		return false
	}
	for _, c := range saved {
		if c.Name == "web_session" && strings.TrimPrefix(c.Domain, ".") == "rednote.com" {
			return true
		}
	}
	return false
}
