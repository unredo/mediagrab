package urlhelp

import (
	"fmt"
	"net/url"
	"testing"
)

func TestToUrl(t *testing.T) {
	t.Run("absolute URL", func(r *testing.T) {
		m3uFileUrl, _ := url.Parse("http://do_not_use:8000")
		urlString := "http://localhost:8000/some/path/here/file.ts"
		res, err := ToAbsoluteUrl(m3uFileUrl, urlString)
		if err != nil || res.String() != urlString {
			r.Errorf("Invalid result URL: %s", res.String())
		}
	})

	t.Run("relative URL", func(r *testing.T) {
		host := "http://localhost:8000"
		path := "/some/path"
		file := "file.m3u8"
		base := fmt.Sprintf("%s%s/%s", host, path, file)

		urls := []string{
			"/other/file.ts",
			"/file.ts",
		}

		for _, current := range urls {
			m3uFileUrl, _ := url.Parse(base)
			res, err := ToAbsoluteUrl(m3uFileUrl, current)
			if err != nil {
				r.Errorf("Invalid URL identified as valid: %s", current)
			}
			if res.String() != fmt.Sprintf("%s%s%s", host, path, current) {
				r.Errorf("Invalid result URL: %s", res.String())
			}
		}
	})
}

func TestIsM3uUrl(t *testing.T) {
	t.Run("valid M3U URL", func(r *testing.T) {
		names := []string{
			"/some/path/file.m3u",
			"/some/path/file.m3u8",
			"/some/path/file.M3U",
			"/some/path/file.M3U8",
		}
		for _, name := range names {
			url, _ := url.Parse(name)
			res := IsM3uUrl(url)
			if res != true {
				t.Errorf("URL %s is not identified as M3U, but should be!", name)
			}
		}
	})
}

func TestIsStream(t *testing.T) {
	t.Run("valid stream", func(r *testing.T) {
		res := IsStream("a_stream.ts")
		if res != true {
			t.Errorf("File is not identified as stream, but should be!")
		}
	})
	t.Run("invalid streams", func(r *testing.T) {
		names := []string{"not_a_stream.txt", "stream.ts ", "str.ts_", "stream.tsx"}
		for _, name := range names {
			res := IsStream(name)
			if res == true {
				r.Errorf("File %s is identified as stream, but should not be!", name)
			}
		}
	})
}
