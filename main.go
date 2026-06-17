package main

import (
	"flag"
	"fmt"
	"net/url"
	"os"

	"github.com/unredo/mediagrab/internal/files"
	"github.com/unredo/mediagrab/internal/logging"
	"github.com/unredo/mediagrab/internal/network"
)

var (
	rawTargetUrl string
	outFileName  string
	usageUrl     = "URL of a hosted m3u file"
	usageOut     = "Name of the output file"
)

func init() {
	flag.StringVar(&rawTargetUrl, "url", "", usageUrl)
	flag.StringVar(&rawTargetUrl, "u", "", usageUrl+" (short)")
	flag.StringVar(&outFileName, "out", "out.ts", usageOut)
	flag.StringVar(&outFileName, "o", "out.ts", usageOut+" (short)")
}

func main() {
	flag.Parse()

	if len(rawTargetUrl) < 1 {
		fmt.Println("No target URL given! Use -h for help.")
		os.Exit(1)
	}

	fmt.Println("\nMedia Grab\n----------")
	fmt.Printf("M3U target URL:  %s\n", rawTargetUrl)
	fmt.Printf("output file:     %s\n\n", outFileName)

	targetUrl, err := url.ParseRequestURI(rawTargetUrl)
	if err != nil {
		logging.Fatalf("URL invalid: %s", err)
	}

	tempDir, err := files.CreateTempDir()
	if err != nil {
		logging.Fatalf("Could not create temporary directory: %s\n", tempDir)
	}
	defer os.RemoveAll(tempDir)

	var urls = network.CollectMediaPartUrls(targetUrl)
	network.StoreMediaParts(urls, tempDir)
	files.ConcatMediaParts(len(urls), tempDir, outFileName)
}
