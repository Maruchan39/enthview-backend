package runtime

import (
	"path/filepath"
	"runtime"
)

func GetDirectory() (string, error) {
	_, filename, _, _ := runtime.Caller(1)
	return filepath.Abs(filepath.Dir(filename))
}
