//go:build !windows

package util

// openWindows is never reached on non-Windows platforms; OpenURL dispatches
// to openCommand instead. It is defined here so the package keeps building.
func openWindows(url string) error {
	return openCommand("xdg-open", url)
}
