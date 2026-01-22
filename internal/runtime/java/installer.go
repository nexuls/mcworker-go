// Package java provides Java installation management for MineWorker.
package java

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	utils "github.com/neuronexul/mineworker-go/internal/utils"
)

const (
	// Adoptium API endpoint for Java binaries
	adoptiumAPIURL = "https://api.adoptium.net/v3"
)

// Installer handles downloading and installing Java runtimes.
type Installer struct {
	paths      *utils.Paths
	httpClient *http.Client
}

// NewInstaller creates a new Java installer.
func NewInstaller(paths *utils.Paths) *Installer {
	return &Installer{
		paths: paths,
		httpClient: &http.Client{
			Timeout: 10 * time.Minute, // Large timeout for downloads
		},
	}
}

// AdoptiumRelease represents a release from the Adoptium API.
type AdoptiumRelease struct {
	Binary struct {
		Package struct {
			Checksum string `json:"checksum"`
			Link     string `json:"link"`
			Name     string `json:"name"`
			Size     int64  `json:"size"`
		} `json:"package"`
		ImageType    string `json:"image_type"`
		Architecture string `json:"architecture"`
		OS           string `json:"os"`
	} `json:"binary"`
	ReleaseName string `json:"release_name"`
	VersionData struct {
		Major int `json:"major"`
	} `json:"version"`
}

// Install downloads and installs a Java runtime.
func (i *Installer) Install(ctx context.Context, version int, vendor string, progress func(msg string)) error {
	// Ensure Java directory exists
	if err := os.MkdirAll(i.paths.JavaDir, 0755); err != nil {
		return fmt.Errorf("failed to create java directory: %w", err)
	}

	// Get platform info
	osName, arch := GetPlatformInfo()

	// Fetch download info from Adoptium API
	if progress != nil {
		progress(fmt.Sprintf("Fetching Java %d download info...", version))
	}

	downloadURL, fileName, err := i.getDownloadURL(ctx, version, vendor, osName, arch)
	if err != nil {
		return fmt.Errorf("failed to get download URL: %w", err)
	}

	// Create temp file for download
	tempFile, err := os.CreateTemp("", "java-download-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tempPath := tempFile.Name()
	tempFile.Close()
	defer os.Remove(tempPath)

	// Download
	if progress != nil {
		progress(fmt.Sprintf("Downloading %s...", fileName))
	}

	if err := i.download(ctx, downloadURL, tempPath); err != nil {
		return fmt.Errorf("download failed: %w", err)
	}

	// Extract
	installDir := i.paths.GetJavaInstallDir(vendor, version)
	if progress != nil {
		progress(fmt.Sprintf("Extracting to %s...", installDir))
	}

	// Remove existing installation if any
	os.RemoveAll(installDir)

	if err := i.extract(tempPath, installDir); err != nil {
		return fmt.Errorf("extraction failed: %w", err)
	}

	// Find the actual JDK directory (often nested one level)
	if err := i.normalizeInstallDir(installDir); err != nil {
		return fmt.Errorf("failed to normalize install directory: %w", err)
	}

	if progress != nil {
		progress("Java installation complete!")
	}

	return nil
}

// getDownloadURL fetches the download URL from Adoptium API.
func (i *Installer) getDownloadURL(ctx context.Context, version int, vendor, osName, arch string) (string, string, error) {
	// Build API URL
	// API: /v3/assets/latest/{feature_version}/{jvm_impl}
	url := fmt.Sprintf("%s/assets/latest/%d/hotspot?architecture=%s&image_type=jdk&os=%s&vendor=eclipse",
		adoptiumAPIURL, version, arch, osName)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", "", err
	}

	resp, err := i.httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var releases []AdoptiumRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return "", "", fmt.Errorf("failed to parse API response: %w", err)
	}

	if len(releases) == 0 {
		return "", "", fmt.Errorf("no releases found for Java %d on %s/%s", version, osName, arch)
	}

	release := releases[0]
	return release.Binary.Package.Link, release.Binary.Package.Name, nil
}

// download downloads a file from URL to the destination path.
func (i *Installer) download(ctx context.Context, url, destPath string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := i.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

// extract extracts the downloaded archive to the install directory.
func (i *Installer) extract(archivePath, destDir string) error {
	// Determine archive type by extension
	if strings.HasSuffix(archivePath, ".zip") || runtime.GOOS == "windows" {
		return i.extractZip(archivePath, destDir)
	}
	return i.extractTarGz(archivePath, destDir)
}

// extractZip extracts a zip archive.
func (i *Installer) extractZip(archivePath, destDir string) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer r.Close()

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	for _, f := range r.File {
		path := filepath.Join(destDir, f.Name)

		// Security check: prevent path traversal
		if !strings.HasPrefix(path, filepath.Clean(destDir)+string(os.PathSeparator)) {
			continue
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(path, 0755)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}

		outFile, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}

		_, err = io.Copy(outFile, rc)
		rc.Close()
		outFile.Close()

		if err != nil {
			return err
		}
	}

	return nil
}

// extractTarGz extracts a tar.gz archive.
func (i *Installer) extractTarGz(archivePath, destDir string) error {
	file, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer file.Close()

	gzr, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		path := filepath.Join(destDir, header.Name)

		// Security check: prevent path traversal
		if !strings.HasPrefix(path, filepath.Clean(destDir)+string(os.PathSeparator)) {
			continue
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				return err
			}

			outFile, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, os.FileMode(header.Mode))
			if err != nil {
				return err
			}

			if _, err := io.Copy(outFile, tr); err != nil {
				outFile.Close()
				return err
			}
			outFile.Close()
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				return err
			}
			if err := os.Symlink(header.Linkname, path); err != nil {
				// Ignore symlink errors on Windows
				if runtime.GOOS != "windows" {
					return err
				}
			}
		}
	}

	return nil
}

// normalizeInstallDir moves nested JDK contents to the root.
// Adoptium packages often have a nested directory like jdk-17.0.1+12/
func (i *Installer) normalizeInstallDir(installDir string) error {
	entries, err := os.ReadDir(installDir)
	if err != nil {
		return err
	}

	// If there's exactly one directory and no bin/ at root, move contents up
	if len(entries) == 1 && entries[0].IsDir() {
		nestedDir := filepath.Join(installDir, entries[0].Name())
		binPath := filepath.Join(nestedDir, "bin")

		if _, err := os.Stat(binPath); err == nil {
			// Move contents up
			nestedEntries, err := os.ReadDir(nestedDir)
			if err != nil {
				return err
			}

			for _, e := range nestedEntries {
				oldPath := filepath.Join(nestedDir, e.Name())
				newPath := filepath.Join(installDir, e.Name())
				if err := os.Rename(oldPath, newPath); err != nil {
					return err
				}
			}

			// Remove the empty nested directory
			os.Remove(nestedDir)
		}
	}

	return nil
}
