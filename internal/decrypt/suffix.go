package decrypt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SuffixForChannels maps an audio channel count to the file-name suffix the
// original used after a successful decryption.
//
// 1 channel -> "_Mono", 2 channels -> "_Stereo". Any other count yields an
// empty string, so the file name is left untouched.
func SuffixForChannels(n int) string {
	switch n {
	case 1:
		return "_Mono"
	case 2:
		return "_Stereo"
	default:
		return ""
	}
}

// AppendChannelSuffix renames path so that its base name carries the suffix
// that matches the channel count, unless it already ends with that suffix.
//
// It returns the new path. A channel count that maps to no suffix leaves the
// file untouched and returns path unchanged.
func AppendChannelSuffix(path string, channels int) (string, error) {
	suffix := SuffixForChannels(channels)
	if suffix == "" {
		return path, nil
	}
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(path, ext)
	if strings.HasSuffix(stem, suffix) {
		return path, nil
	}
	newPath := stem + suffix + ext
	if err := os.Rename(path, newPath); err != nil {
		return path, fmt.Errorf("decrypt: cannot rename %s to %s: %w", path, newPath, err)
	}
	return newPath, nil
}
