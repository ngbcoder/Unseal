package decrypt

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// DefaultFFmpegDownloadURL is the static Windows build fetched on first run
// when ffmpeg is not available on PATH or in the bundled directory.
//
// It is an "essentials" build from gyan.dev, which ships ffmpeg.exe and
// ffprobe.exe. The URL is overridable through UNSEAL_FFMPEG_URL for tests.
const DefaultFFmpegDownloadURL = "https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip"

// downloadURL returns the URL to fetch, honouring the override env var.
func downloadURL() string {
	if u := os.Getenv("UNSEAL_FFMPEG_URL"); u != "" {
		return u
	}
	return DefaultFFmpegDownloadURL
}

// ffmpegBinaryName returns the platform-specific ffmpeg executable name.
func ffmpegBinaryName() string {
	if runtime.GOOS == "windows" {
		return "ffmpeg.exe"
	}
	return "ffmpeg"
}

// ffprobeBinaryName returns the platform-specific ffprobe executable name.
func ffprobeBinaryName() string {
	if runtime.GOOS == "windows" {
		return "ffprobe.exe"
	}
	return "ffprobe"
}

// Ensure makes sure ffmpeg is available in dir, downloading it on first use on
// Windows.
//
// It returns the path to the ffmpeg executable. If ffmpeg already exists in
// dir it is reused. On non-Windows platforms the system PATH is consulted
// instead of downloading, because a static build is not fetched there.
func Ensure(ctx context.Context, dir string, progress func(float64)) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("decrypt: cannot create the tools directory: %w", err)
	}

	ffmpegPath := filepath.Join(dir, ffmpegBinaryName())
	if _, err := os.Stat(ffmpegPath); err == nil {
		// Already present; trust it.
		return ffmpegPath, nil
	}

	if runtime.GOOS != "windows" {
		if p := os.Getenv("UNSEAL_FFMPEG"); p != "" {
			if _, err := os.Stat(p); err == nil {
				return p, nil
			}
		}
		if p, err := exec.LookPath("ffmpeg"); err == nil {
			return p, nil
		}
		return "", fmt.Errorf("decrypt: ffmpeg is not installed; install it via your package manager or set UNSEAL_FFMPEG")
	}

	// Download the archive.
	tmp, err := os.CreateTemp(dir, "ffmpeg-*.zip")
	if err != nil {
		return "", fmt.Errorf("decrypt: cannot create a temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL(), nil)
	if err != nil {
		return "", fmt.Errorf("decrypt: cannot build the download request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		tmp.Close()
		return "", fmt.Errorf("decrypt: cannot download ffmpeg: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		tmp.Close()
		return "", fmt.Errorf("decrypt: unexpected status %d downloading ffmpeg", resp.StatusCode)
	}

	total := resp.ContentLength
	var downloaded int64
	buf := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil {
			tmp.Close()
			return "", err
		}
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := tmp.Write(buf[:n]); werr != nil {
				tmp.Close()
				return "", fmt.Errorf("decrypt: cannot write the download: %w", werr)
			}
			downloaded += int64(n)
			if progress != nil && total > 0 {
				progress(float64(downloaded) / float64(total))
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			tmp.Close()
			return "", fmt.Errorf("decrypt: download failed: %w", rerr)
		}
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("decrypt: cannot close the download: %w", err)
	}

	// Extract ffmpeg.exe and ffprobe.exe from the archive.
	if err := extractFFmpeg(tmpName, dir); err != nil {
		return "", err
	}
	if progress != nil {
		progress(1.0)
	}
	if _, err := os.Stat(ffmpegPath); err != nil {
		return "", fmt.Errorf("decrypt: ffmpeg.exe was not found in the archive")
	}
	return ffmpegPath, nil
}

// extractFFmpeg pulls ffmpeg.exe and ffprobe.exe out of the archive into dir.
func extractFFmpeg(archive, dir string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return fmt.Errorf("decrypt: cannot open the ffmpeg archive: %w", err)
	}
	defer zr.Close()

	wanted := map[string]bool{
		strings.ToLower(ffmpegBinaryName()):  true,
		strings.ToLower(ffprobeBinaryName()): true,
	}
	found := false
	for _, f := range zr.File {
		base := filepath.Base(f.Name)
		if !wanted[strings.ToLower(base)] {
			continue
		}
		// Only extract the first occurrence.
		dest := filepath.Join(dir, base)
		if _, err := os.Stat(dest); err == nil {
			continue
		}
		if err := extractZipFile(f, dest); err != nil {
			return err
		}
		found = true
	}
	if !found {
		// Maybe already present; not an error.
	}
	return nil
}

func extractZipFile(f *zip.File, dest string) error {
	rc, err := f.Open()
	if err != nil {
		return fmt.Errorf("decrypt: cannot open %s in the archive: %w", f.Name, err)
	}
	defer rc.Close()

	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		// If it already exists, skip.
		if os.IsExist(err) {
			return nil
		}
		return fmt.Errorf("decrypt: cannot create %s: %w", dest, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, rc); err != nil {
		return fmt.Errorf("decrypt: cannot extract %s: %w", f.Name, err)
	}
	return nil
}
