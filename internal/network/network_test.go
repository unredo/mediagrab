package network

import (
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/unredo/mediagrab/internal/files"
)

func TestStoreFile(t *testing.T) {
	t.Run("Store non media stream file", func(t *testing.T) {
		res := storeFile("http://localhost:8000/nostream.m3u", "", "test.tmp")
		if res == nil {
			t.Fatalf("Result is %s, should be error", res)
		}
	})
	t.Run("Store media stream file", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte{'x', 'y', 'z'})
		}))
		defer server.Close()

		tempDir, err := files.CreateTempDir()
		if err != nil {
			log.Fatalf("Could not create temporary directory: %s\n", tempDir)
		}
		defer os.RemoveAll(tempDir)

		testUrl, err := url.ParseRequestURI(server.URL)
		res := storeFile(testUrl.JoinPath("some.ts").String(), tempDir, "test.tmp")
		if res != nil {
			t.Fatalf("Response is %s, should be nil", res)
		}

		stat, err := os.Lstat(filepath.Join(tempDir, "test.tmp"))
		if err != nil {
			t.Fatalf("Could not open stored file: %s", err)
		}
		if stat.Size() != 3 {
			t.Fatalf("File size is %d, should be 3", stat.Size())
		}
		f, err := os.Open(filepath.Join(tempDir, "test.tmp"))
		if err != nil {
			t.Fatalf("Could not read from file: %s", err)
		}

		content := make([]byte, stat.Size())
		_, err = f.Read(content)
		if err != nil {
			t.Fatalf("Error while reading bytes: %v", err)
		}
		if string(content) != "xyz" {
			t.Fatalf("Read %s, should be xyz", content)
		}
	})
}

func TestGetResponseBody(t *testing.T) {
	t.Run("valid call", func(r *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte{'x', 'y', 'z'})
		}))
		defer server.Close()

		res, err := getResponseBody(server.URL)
		if err != nil {
			r.Errorf("Error occured: %s", err)
		}
		if string(res) != "xyz" {
			r.Errorf("Wrong result %s", res)
		}
	})

	t.Run("internal server error", func(r *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "oh no", http.StatusInternalServerError)
		}))
		defer server.Close()

		res, err := getResponseBody(server.URL)
		if res != nil || err.Error() != "Request failed: 500" {
			r.Errorf("Error not handled correctly: %s", err)
		}
	})
}

func TestIsM3uFile(t *testing.T) {
	t.Run("valid M3U string", func(r *testing.T) {
		res := isM3uFile("#EXTM3U\n#Something\n\n")
		if res != true {
			r.Errorf("File is not identified as M3U, but should be!")
		}
	})
	t.Run("invalid M3U string", func(r *testing.T) {
		names := []string{"#Something\n", " \n#EXTM3U\n", "  \n", "#EXTM3U \n"}
		for _, name := range names {
			res := isM3uFile(name)
			if res == true {
				t.Errorf("File %s is identified as M3U, but should not be!", name)
			}
		}
	})
}
