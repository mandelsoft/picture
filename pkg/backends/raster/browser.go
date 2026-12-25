// Package raster is the backend of raster images: PNG and JPEG. The
// description is rendered to SVG by the SVG backend, which is converted by
// a headless Chrome, Chromium or Edge browser, taken from the environment
// variable CHROME or searched at the usual locations. It registers itself
// as backends png and jpeg.
package raster

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
)

var sizeExp = regexp.MustCompile(`<svg[^>]*\swidth="([0-9.]+)"[^>]*\sheight="([0-9.]+)"`)

// Browser returns the browser used for the conversion.
func Browser() (string, error) {
	if c := os.Getenv("CHROME"); c != "" {
		return c, nil
	}
	var candidates []string
	switch runtime.GOOS {
	case "windows":
		for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
			if d := os.Getenv(env); d != "" {
				candidates = append(candidates,
					filepath.Join(d, "Google", "Chrome", "Application", "chrome.exe"),
					filepath.Join(d, "Chromium", "Application", "chrome.exe"),
					filepath.Join(d, "Microsoft", "Edge", "Application", "msedge.exe"))
			}
		}
	case "darwin":
		candidates = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no Chrome or Chromium browser found (set CHROME)")
}

// Convert converts the SVG file in to the PNG file out with the device
// scale factor scale.
func Convert(in, out string, scale float64) error {
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	m := sizeExp.FindSubmatch(data)
	if m == nil {
		return fmt.Errorf("%s: no width and height found", in)
	}
	w, _ := strconv.ParseFloat(string(m[1]), 64)
	h, _ := strconv.ParseFloat(string(m[2]), 64)
	absIn, err := filepath.Abs(in)
	if err != nil {
		return err
	}
	absOut, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	chrome, err := Browser()
	if err != nil {
		return err
	}
	_ = os.Remove(absOut)
	cmd := exec.Command(chrome,
		"--headless=new", "--disable-gpu", "--hide-scrollbars", "--no-first-run",
		"--default-background-color=ffffffff",
		fmt.Sprintf("--force-device-scale-factor=%g", scale),
		"--screenshot="+absOut,
		fmt.Sprintf("--window-size=%d,%d", int(math.Ceil(w)), int(math.Ceil(h))),
		"file:///"+filepath.ToSlash(absIn))
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", chrome, err, output)
	}
	if _, err := os.Stat(absOut); err != nil {
		return fmt.Errorf("%s: no screenshot written", in)
	}
	return nil
}
