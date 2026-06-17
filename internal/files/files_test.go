package files

import (
	"log"
	"os"
	"path/filepath"
	"testing"
)

func TestAppendFile(t *testing.T) {
	tempDir, err := CreateTempDir()
	if err != nil {
		log.Fatalf("Could not create temporary directory: %s\n", tempDir)
	}
	defer os.RemoveAll(tempDir)

	outName := filepath.Join(tempDir, "out.txt")
	inFile := filepath.Join(tempDir, "temp.txt")
	o, _ := os.Create(outName)
	f, _ := os.Create(inFile)
	f.WriteString("testing...")
	f.Close()

	appendFile(o, inFile)
	appendFile(o, inFile)
	o.Close()

	r, _ := os.Open(outName)
	defer r.Close()
	content := make([]byte, 20)
	r.Read(content)

	if string(content) != "testing...testing..." {
		t.Fatalf("Wrong content %s", content)
	}
}

func TestTempFileName(t *testing.T) {
	t.Run("Valid temp file name", func(t *testing.T) {
		expected := "part20.ts"
		res := GetTempfileName(20)
		if res != expected {
			t.Fatalf("Wrong temp file name: %s, should be %s", res, expected)
		}
	})
	t.Run("Invalid temp file name", func(t *testing.T) {
		defer func() { recover() }()
		GetTempfileName(-1)
		t.Errorf("Should have panicked!")
	})
}
