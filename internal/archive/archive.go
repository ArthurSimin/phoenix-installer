// Package archive unpacks Phoenix's brotli distro and macOS zip packages.
package archive

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/tmpdir"
	"github.com/andybalholm/brotli"
)

// UnpackDistro extracts the `files/` tree from a brotli-compressed tar and
// returns its root. Entries outside `files/` are ignored.
func UnpackDistro(src, dst string) (string, error) {
	f, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer f.Close()

	root := filepath.Join(dst, "files")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}

	tr := tar.NewReader(brotli.NewReader(f))
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}

		name := path.Clean(hdr.Name)
		if name == "files" {
			continue
		}
		if !strings.HasPrefix(name, "files/") {
			continue
		}
		rel := path.Clean(strings.TrimPrefix(name, "files/"))
		dest, ok := safeJoin(root, rel)
		if !ok || dest == root {
			continue
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return "", err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return "", err
			}
			out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(hdr.Mode)&0o777)
			if err != nil {
				return "", err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return "", err
			}
			if err := out.Close(); err != nil {
				return "", err
			}
		case tar.TypeSymlink:
			if strings.HasPrefix(hdr.Linkname, "/") || strings.Contains(hdr.Linkname, "..") {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return "", err
			}
			_ = os.Remove(dest)
			if err := os.Symlink(hdr.Linkname, dest); err != nil {
				return "", err
			}
		}
	}

	return root, nil
}

// UnpackZip extracts a zip (macOS zips) into dst.
func UnpackZip(src, dst string) error {
	zr, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer zr.Close()

	for _, f := range zr.File {
		name := path.Clean(f.Name)
		if name == "." || strings.HasPrefix(name, "../") || strings.HasPrefix(name, "/") {
			continue
		}
		dest, ok := safeJoin(dst, name)
		if !ok {
			continue
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
			continue
		}
		if f.Mode()&os.ModeSymlink != 0 {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			target, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return err
			}
			link := string(target)
			if strings.HasPrefix(link, "/") || strings.Contains(link, "..") {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			_ = os.Remove(dest)
			if err := os.Symlink(link, dest); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, f.Mode()&0o777)
		if err != nil {
			rc.Close()
			return err
		}
		if _, err := io.Copy(out, rc); err != nil {
			out.Close()
			rc.Close()
			return err
		}
		out.Close()
		rc.Close()
	}
	return nil
}

// VersionFromDesktop reads X-AppImage-Version from a .desktop file.
func VersionFromDesktop(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()

	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if strings.HasPrefix(line, "X-AppImage-Version=") {
			return strings.TrimSpace(strings.TrimPrefix(line, "X-AppImage-Version=")), nil
		}
	}
	if err := scan.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("no X-AppImage-Version in %s", file)
}

// SniffDistroVersion finds a version inside an unpacked `files/` tree.
func SniffDistroVersion(filesRoot string, p model.Platform) (string, error) {
	switch p.OS {
	case model.Linux:
		matches, _ := filepath.Glob(filepath.Join(filesRoot, "share", "applications", "*.desktop"))
		if len(matches) == 0 {
			matches, _ = filepath.Glob(filepath.Join(filesRoot, "*.desktop"))
		}
		for _, m := range matches {
			if v, err := VersionFromDesktop(m); err == nil {
				return v, nil
			}
		}
		return "", fmt.Errorf("no desktop version in %s", filesRoot)
	case model.Darwin:
		matches, _ := filepath.Glob(filepath.Join(filesRoot, "*.app", "Contents", "Info.plist"))
		if len(matches) == 0 {
			return "", fmt.Errorf("no app bundle in %s", filesRoot)
		}
		return macVersion(matches[0])
	default:
		// Windows packages carry their version in the executable resource,
		// which we let the source label stand in for.
		return "", fmt.Errorf("no distro version on %s", p.OS)
	}
}

// SniffAppImageVersion extracts a .desktop from an AppImage and reads its
// version. Linux only; other platforms return an error.
func SniffAppImageVersion(appImage string) (string, error) {
	if _, err := os.Stat(appImage); err != nil {
		return "", err
	}
	tmp, err := tmpdir.New("phoenix-sniff-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)

	cmd := exec.Command(appImage, "--appimage-extract", "*.desktop")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("appimage extract: %v: %s", err, strings.TrimSpace(string(out)))
	}
	matches, _ := filepath.Glob(filepath.Join(tmp, "squashfs-root", "*.desktop"))
	for _, m := range matches {
		if v, err := VersionFromDesktop(m); err == nil {
			return v, nil
		}
	}
	return "", fmt.Errorf("no desktop version in %s", appImage)
}

var (
	plistString = regexp.MustCompile(`<key>CFBundleShortVersionString</key>\s*<string>([^<]+)</string>`)
	plistBuild  = regexp.MustCompile(`<key>CFBundleVersion</key>\s*<string>([^<]+)</string>`)
)

func macVersion(plist string) (string, error) {
	if out, err := exec.Command("/usr/bin/plutil", "-convert", "json", "-o", "-", plist).Output(); err == nil {
		var v struct {
			Release string `json:"CFBundleShortVersionString"`
			Build   string `json:"CFBundleVersion"`
		}
		if json.Unmarshal(bytes.TrimSpace(out), &v) == nil && v.Release != "" {
			if v.Build != "" && !strings.HasSuffix(v.Release, "."+v.Build) {
				return v.Release + "." + v.Build, nil
			}
			return v.Release, nil
		}
	}
	body, err := os.ReadFile(plist)
	if err != nil {
		return "", err
	}
	release := plistString.FindSubmatch(body)
	build := plistBuild.FindSubmatch(body)
	if release == nil {
		return "", fmt.Errorf("no version in %s", plist)
	}
	if build != nil {
		return string(release[1]) + "." + string(build[1]), nil
	}
	return string(release[1]), nil
}

func safeJoin(root, rel string) (string, bool) {
	rel = path.Clean("/" + rel)
	rel = strings.TrimPrefix(rel, "/")
	dest := filepath.Join(root, filepath.FromSlash(rel))
	if dest != root && !strings.HasPrefix(dest, root+string(os.PathSeparator)) {
		return "", false
	}
	return dest, true
}
