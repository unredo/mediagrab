package logging

import (
	"log"
	"os"
)

var (
	info  *log.Logger
	error *log.Logger
)

func init() {
	info = log.New(os.Stderr, "INFO\t", log.LstdFlags)
	error = log.New(os.Stderr, "ERROR\t", log.LstdFlags)
}

func Printf(format string, a ...any) {
	info.Printf(format, a...)
}

func Errorf(format string, a ...any) {
	error.Printf(format, a...)
}

func Fatalf(format string, a ...any) {
	error.Fatalf(format, a...)
}
