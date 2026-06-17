package urlhelp

import (
	"net/url"
	"strings"
)

func ToAbsoluteUrl(m3uFileUrl *url.URL, maybeUrl string) (*url.URL, error) {
	targetUrl, err := url.Parse(maybeUrl)
	if err != nil {
		return nil, err
	}
	if targetUrl.IsAbs() {
		return targetUrl, nil
	}

	return m3uFileUrl.JoinPath("../", maybeUrl), nil
}

func IsStream(url string) bool {
	return strings.HasSuffix(url, ".ts")
}

func IsM3uUrl(url *url.URL) bool {
	for _, suf := range []string{".m3u", ".m3u8", ".M3U", ".M3U8"} {
		if strings.HasSuffix(url.Path, suf) {
			return true
		}
	}
	return false
}
