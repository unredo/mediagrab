package mediahelp

import (
	"net/url"
	"strings"
	"testing"
)

var streamInfoData string = `#EXTM3U
#EXT-X-VERSION:6

#EXT-X-STREAM-INF:BANDWIDTH=64000,CODECS="mp4a.40.2",AVERAGE-BANDWIDTH=64000
http://some.server.org/files/media.m3u8

#EXT-X-STREAM-INF:BANDWIDTH=192000,CODECS="mp4a.40.2",AVERAGE-BANDWIDTH=192000
http://some.server.org/files/media-large.m3u8
`

var playlistData string = `#EXTM3U
#EXT-X-VERSION:6
#EXT-X-PLAYLIST-TYPE:VOD

#SOMETHING
http://media.server.org/some/path/1/2/3/media01.ts

#SOMETHING
http://media.server.org/some/path/1/2/3/media02.ts

#SOMETHING
http://media.server.org/some/path/1/2/3/media03.ts
`

var playlistRelativeData string = `#EXTM3U
#EXT-X-VERSION:6
#EXT-X-PLAYLIST-TYPE:VOD

#SOMETHING
/some/path/1/2/3/media01.ts

#SOMETHING
/some/path/1/2/3/media02.ts

#SOMETHING
/some/path/1/2/3/media03.ts
`

var noneData string = `#Not what we want

#More nonsense
http://www.wikipedia.com
`

func TestGetFileType(t *testing.T) {
	testData := []struct {
		data     string
		dataType int
	}{{
		data:     streamInfoData,
		dataType: STREAMINFO,
	}, {
		data:     playlistData,
		dataType: PLAYLIST,
	}, {
		data:     noneData,
		dataType: NONE,
	}}

	for _, d := range testData {
		res := GetFileType(d.data)
		if res != d.dataType {
			t.Fatalf("Wrong type %d, should be 1", res)
		}
	}
}

func TestParseStreamInfo(t *testing.T) {
	t.Run("Premature end of file", func(t *testing.T) {
		lines := strings.Split(streamInfoData, "\n")
		data := strings.Join(lines[:7], "\n")
		_, err := ParseStreamInfo(data)
		if err == nil || !strings.HasPrefix(err.Error(), "Premature end") {
			t.Fatalf("No error while premature end of file")
		}
	})
	t.Run("Valid file", func(t *testing.T) {
		res, err := ParseStreamInfo(streamInfoData)
		if err != nil {
			t.Fatalf("Failed to parse, %s", err)
		}
		if len(res) != 2 {
			t.Fatalf("Wrong number of results %d instead of 2", len(res))
		}

		for _, value := range []struct {
			result *StreamInfo
			url    string
			data   string
		}{
			{
				result: res[0],
				url:    "http://some.server.org/files/media.m3u8",
				data:   "BANDWIDTH=64000 CODECS=\"mp4a.40.2\" AVERAGE-BANDWIDTH=64000",
			},
			{
				result: res[1],
				url:    "http://some.server.org/files/media-large.m3u8",
				data:   "BANDWIDTH=192000 CODECS=\"mp4a.40.2\" AVERAGE-BANDWIDTH=192000",
			},
		} {
			if value.result.Url.String() != value.url {
				t.Fatalf("Wrong URL %s", value.result.Url.String())
			}
			if strings.Join(value.result.Data, " ") != value.data {
				t.Fatalf("Wrong data %s, instead %s", strings.Join(value.result.Data, ""), value.data)
			}
		}

	})
}

func TestParsePlaylist(t *testing.T) {
	hostUrl := "http://media.server.org"
	baseUrl := strings.Join([]string{hostUrl, "/some/path/1/2/3/"}, "")

	check := func(res []*url.URL) {
		if len(res) != 3 {
			t.Fatalf("Wrong number of URLs %d", len(res))
		}
		for _, value := range []struct {
			expected string
			actual   string
		}{{
			actual:   res[0].String(),
			expected: strings.Join([]string{baseUrl, "media01.ts"}, ""),
		}, {
			actual:   res[1].String(),
			expected: strings.Join([]string{baseUrl, "media02.ts"}, ""),
		}, {
			actual:   res[2].String(),
			expected: strings.Join([]string{baseUrl, "media03.ts"}, ""),
		}} {
			if value.actual != value.expected {
				t.Fatalf("Wrong URL %s, should be %s", value.actual, value.expected)
			}
		}
	}
	t.Run("Absolute URLs", func(t *testing.T) {
		someUrl, _ := url.Parse("")
		res, err := ParsePlaylist(someUrl, playlistData)
		if err != nil {
			t.Fatalf("Parsing error: %s", err)
		}
		check(res)
	})
	t.Run("Relative URLs", func(t *testing.T) {
		someUrl, _ := url.ParseRequestURI(hostUrl)
		res, err := ParsePlaylist(someUrl, playlistRelativeData)
		if err != nil {
			t.Fatalf("Parsing error: %s", err)
		}
		check(res)
	})
}
