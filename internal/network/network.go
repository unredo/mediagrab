package network

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/unredo/mediagrab/internal/files"
	"github.com/unredo/mediagrab/internal/logging"
	"github.com/unredo/mediagrab/internal/mediahelp"
	"github.com/unredo/mediagrab/internal/urlhelp"
)

var (
	client *http.Client
)

func init() {
	client = &http.Client{
		Timeout: time.Second * 5,
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout: time.Second,
			}).DialContext,
			MaxConnsPerHost:       10,
			MaxIdleConns:          20,
			IdleConnTimeout:       time.Second * 10,
			ResponseHeaderTimeout: time.Second * 5,
		},
	}
}

func CollectMediaPartUrls(targetUrl *url.URL) []*url.URL {
	var urls = []*url.URL{}
	for {
		body, err := getResponseBody(targetUrl.String())
		if err != nil {
			logging.Fatalf("Failed to fetch %s\n", targetUrl.String())
		}

		if !isM3uFile(string(body)) {
			logging.Fatalf("Got an invalid M3U file!\n")
		}

		fileType := mediahelp.GetFileType(string(body))

		switch fileType {
		case mediahelp.STREAMINFO:
			targetUrl = handleMediaInfo(string(body))
			continue
		case mediahelp.PLAYLIST:
			return handlePlaylist(targetUrl, string(body))
		}

		break
	}
	return urls
}

func handleMediaInfo(data string) *url.URL {
	streamInfo, err := mediahelp.ParseStreamInfo(data)
	if err != nil {
		logging.Fatalf("Failed to parse strea info: %s", err)
	}

	fmt.Printf("\nFound links to playlists. Choose one (0 to %d)\n\n", len(streamInfo)-1)
	for i, info := range streamInfo {
		fmt.Printf("%2d) %s\n", i, strings.Join(info.Data, " "))
		fmt.Printf("    %s\n", info.Url.String())
	}
	fmt.Printf("\n Your choice: ")

	var userInput int
	_, err = fmt.Scanf("%d", &userInput)
	if err != nil || userInput < 0 || userInput >= len(streamInfo) {
		os.Exit(0)
	}

	fmt.Println()

	return streamInfo[userInput].Url
}

func handlePlaylist(targetUrl *url.URL, data string) []*url.URL {
	urls, err := mediahelp.ParsePlaylist(targetUrl, data)
	if err != nil {
		logging.Fatalf("Failed to parse playlist: %s", err)
	}
	if len(urls) < 1 {
		logging.Printf("No media stream URL found. Stopping operation.\n")
		os.Exit(0)
	}
	return urls
}

func StoreMediaParts(urls []*url.URL, tempDir string) {
	var wg sync.WaitGroup
	for i, current := range urls {
		wg.Go(
			func() {
				if err := storeFile(current.String(), tempDir, files.GetTempfileName(i)); err != nil {
					logging.Fatalf("Failed to fetch %s\n", current.String())
				}
			},
		)
		if i%10 == 5 {
			time.Sleep(time.Second * 2)
		}
	}
	wg.Wait()
}

func storeFile(url, outDir, outFile string) error {
	logging.Printf("Storing: %s\n", url)

	if !urlhelp.IsStream(url) {
		logging.Printf("Non stream URL found: %s\n", url)
		return fmt.Errorf("Found non stream URL")
	}

	response, err := client.Get(url)
	if err != nil {
		logging.Errorf("Failed to get URL: %s\n", err)
		return err
	}
	defer response.Body.Close()

	if err = files.StoreResponseBody(outDir, outFile, response.Body); err != nil {
		return err
	}
	return nil
}

func getResponseBody(url string) ([]byte, error) {
	logging.Printf("Fetching: %s\n", url)

	result, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	if result.StatusCode < 200 || result.StatusCode > 399 {
		return nil, fmt.Errorf("Request failed: %d", result.StatusCode)
	}
	defer result.Body.Close()

	body, err := io.ReadAll(result.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func isM3uFile(data string) bool {
	lines := strings.Split(data, "\n")
	if len(lines) < 1 || lines[0] != "#EXTM3U" {
		return false
	}
	return true
}
