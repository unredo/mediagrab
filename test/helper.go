package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"log"
	"os"
)

var (
	idxFileName  string = "index.m3u8"
	listFileName string = "nextindex.m3u8"
)

func main() {
	numFiles := 100

	fileSystem := os.DirFS(".")
	fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Fatal(err)
		}
		if path == "helper.go" {
			return nil
		}
		os.Remove(path)
		return nil
	})

	indexFile := createM3u(idxFileName, "")
	for range 2 {
		fmt.Fprintf(indexFile, "#EXT-X-STREAM-INF:BANDWIDTH=64000,CODECS=\"opus\",AVERAGE-BANDWIDTH=64000\n")
		fmt.Fprintf(indexFile, "http://localhost:8000/%s\n\n", listFileName)
	}
	defer indexFile.Close()

	listFile := createM3u("nextindex.m3u8", "#EXT-X-PLAYLIST-TYPE:VOD\n\n")
	defer listFile.Close()

	for i := range numFiles {
		name := fmt.Sprintf("%02d_part.ts", i)
		part, err := os.Create(name)
		if err != nil {
			log.Fatal(err)
		}
		defer part.Close()
		fmt.Fprintf(part, "%02d_", i)
		part.Write(bytes.Repeat([]byte{'x'}, 100000))
		fmt.Fprintf(listFile, "http://localhost:8000/%s\n\n", name)
	}
}

func createM3u(name string, typeInfo string) *os.File {
	file, err := os.Create(name)
	if err != nil {
		log.Fatal(err)
	}
	file.WriteString("#EXTM3U\n\n")
	fmt.Fprintf(file, "%s", typeInfo)
	return file
}
