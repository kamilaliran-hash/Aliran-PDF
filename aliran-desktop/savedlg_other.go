//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Without a native dialog (tests on Linux): ALIRAN_TEST_SAVE="/path/file|filterIndex".
func saveDialog(name, dir string, filters []saveFilter, index int) (string, int, bool, error) {
	v := os.Getenv("ALIRAN_TEST_SAVE")
	if v == "" {
		return "", 0, false, nil
	}
	parts := strings.SplitN(v, "|", 2)
	fi := index
	if len(parts) == 2 {
		fi, _ = strconv.Atoi(parts[1])
	}
	p := parts[0]
	if strings.HasSuffix(p, "/") {
		p = filepath.Join(p, name)
	}
	return p, fi, true, nil
}
