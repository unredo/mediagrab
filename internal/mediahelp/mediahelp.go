package mediahelp

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/unredo/mediagrab/internal/urlhelp"
)

const (
	PLAYLIST int = iota
	STREAMINFO
	NONE
)

type StreamInfo struct {
	Url  *url.URL
	Data []string
}

func GetFileType(data string) int {
	for line := range strings.SplitSeq(data, "\n") {
		if strings.HasPrefix(line, "#EXT-X-STREAM-INF") {
			return STREAMINFO
		}
		if strings.HasPrefix(line, "#EXT-X-PLAYLIST-TYPE") {
			return PLAYLIST
		}
	}
	return NONE
}

func ParsePlaylist(playlistUrl *url.URL, data string) ([]*url.URL, error) {
	result := []*url.URL{}
	for line := range strings.SplitSeq(data, "\n") {
		line := strings.Trim(line, " ")

		if len(line) < 1 || line[0] == '#' {
			continue
		}

		url, err := urlhelp.ToAbsoluteUrl(playlistUrl, line)
		if err != nil {
			return nil, err
		}
		result = append(result, url)
	}
	return result, nil
}

func ParseStreamInfo(data string) ([]*StreamInfo, error) {
	result := []*StreamInfo{}
	lines := strings.Split(data, "\n")
	index := 0

	for {
		if index == len(lines) {
			break
		}

		line := strings.Trim(lines[index], " ")

		if len(line) < 1 {
			index++
			continue
		}

		if strings.HasPrefix(line, "#EXT-X-STREAM-INF:") {
			info := StreamInfo{}
			streamData := []string{}

			attributes := strings.Split(line, ":")
			for value := range strings.SplitSeq(attributes[1], ",") {
				streamData = append(streamData, value)
			}

			if len(lines) <= index+1 {
				return nil, fmt.Errorf("Premature end of file on line %d", index+1)
			}

			url, err := url.ParseRequestURI(lines[index+1])
			if err != nil {
				return nil, err
			}
			if !urlhelp.IsM3uUrl(url) {
				return nil, fmt.Errorf("Non M3U URL in stream info file: %s", url.String())
			}

			info.Url = url
			info.Data = streamData
			result = append(result, &info)
			index += 2
			continue
		}

		index++
	}

	return result, nil
}
