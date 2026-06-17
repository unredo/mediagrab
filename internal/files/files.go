package files

import (
	"bufio"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path"

	"github.com/unredo/mediagrab/internal/logging"
)

func ConcatMediaParts(numFiles int, tempDir, outFile string) {
	logging.Printf("Concatenating media\n")

	file, err := os.Create(outFile)
	if err != nil {
		logging.Fatalf("Could not create output file!\n")
	}
	defer file.Close()

	for i := range numFiles {
		filePath := path.Join(tempDir, GetTempfileName(i))
		if _, err := os.Lstat(filePath); err != nil {
			logging.Fatalf("Missing file %s, cannot concatenate!\n", filePath)
		}
	}

	for i := range numFiles {
		appendFile(file, path.Join(tempDir, GetTempfileName(i)))
	}
}

func appendFile(outFile *os.File, inFile string) {
	source, err := os.Open(inFile)
	if err != nil {
		logging.Fatalf("Failed to open file %s: %s", inFile, err)
	}

	writer := bufio.NewWriter(outFile)
	if _, err = io.Copy(writer, source); err != nil {
		logging.Fatalf("Failed to append to file %s: %s\n", outFile.Name(), err)
	}
	if err = writer.Flush(); err != nil {
		logging.Fatalf("Failed to flush file %s: %s\n", outFile.Name(), err)
	}
}

func GetTempfileName(count int) string {
	if count < 0 {
		panic("count < 0")
	}
	return fmt.Sprintf("part%d.ts", count)
}

func CreateTempDir() (string, error) {
	tempDir, err := os.MkdirTemp("", fmt.Sprintf("stream_store_%d", rand.UintN(1000)))
	if err != nil {
		return "", err
	}
	return tempDir, nil
}

func StoreResponseBody(filePath, fileName string, data io.ReadCloser) error {
	path := path.Join(filePath, fileName)
	file, err := os.Create(path)
	if err != nil {
		logging.Errorf("Failed to create file: %s\n", err)
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	if _, err = io.Copy(writer, data); err != nil {
		logging.Errorf("Failed to write file %s\n", path)
		return err
	}
	if err = writer.Flush(); err != nil {
		logging.Errorf("Failed to flush file %s\n", path)
		return err
	}
	return nil
}
