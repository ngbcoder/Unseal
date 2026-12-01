package export

import (
	"fmt"
	"strings"

	"github.com/ngbcoder/Unseal/internal/util"
)

// DeriveDownloadFileName builds the base name (without extension) of a
// downloaded payload, following the documented rule:
//
//	<title pruned, truncated to 20 chars>_<ASIN>_LC[_<bitrate>][_<samplerate>]
//
// bitrate and sampleRate are optional: when either is zero or negative the
// corresponding segment is omitted.
func DeriveDownloadFileName(title, asin string, bitrate, sampleRate int) string {
	pruned := util.Prune(title)
	runes := []rune(pruned)
	if len(runes) > 20 {
		runes = runes[:20]
	}
	name := string(runes) + "_" + asin + "_LC"
	if bitrate > 0 && sampleRate > 0 {
		name += fmt.Sprintf("_%d_%d", bitrate, sampleRate)
	} else if bitrate > 0 {
		name += fmt.Sprintf("_%d", bitrate)
	}
	// Keep the name tidy: no trailing spaces.
	name = strings.TrimSpace(name)
	return name
}
