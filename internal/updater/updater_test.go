package updater

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/winstonajr/mestrion/internal/i18n"
)

func TestFetchLatest(t *testing.T) {
	setUpdaterTestLanguage(t)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if got := r.Header.Get("User-Agent"); got != "mestrion-updater" {
			t.Errorf("User-Agent = %q, want mestrion-updater", got)
		}
		_, _ = w.Write([]byte(`{"tag_name":"v9.8.7","assets":[{"name":"archive","browser_download_url":"https://github.com/archive"}]}`))
	}))
	defer server.Close()

	release, err := fetchLatest(context.Background(), server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if release.TagName != "v9.8.7" || len(release.Assets) != 1 || release.Assets[0].Name != "archive" {
		t.Fatalf("release = %+v", release)
	}
}

func TestFetchLatestRejectsBadResponses(t *testing.T) {
	setUpdaterTestLanguage(t)
	tests := []struct {
		name       string
		status     int
		body       string
		wantErrSub string
	}{
		{name: "http error", status: http.StatusServiceUnavailable, body: "down", wantErrSub: "HTTP 503"},
		{name: "invalid JSON", status: http.StatusOK, body: "{", wantErrSub: "decode"},
		{name: "missing tag", status: http.StatusOK, body: `{}`, wantErrSub: "empty release tag"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			_, err := fetchLatest(context.Background(), server.Client(), server.URL)
			if err == nil || !strings.Contains(err.Error(), tt.wantErrSub) {
				t.Fatalf("fetchLatest() error = %v, want substring %q", err, tt.wantErrSub)
			}
		})
	}
}

func TestAssetNames(t *testing.T) {
	setUpdaterTestLanguage(t)
	tests := []struct {
		name          string
		goos          string
		goarch        string
		wantArchive   string
		wantChecksums string
		wantErr       bool
		tag           string
	}{
		{name: "linux", goos: "linux", goarch: "amd64", wantArchive: "mestrion_1.2.3_linux_amd64.tar.gz", wantChecksums: "mestrion_1.2.3_checksums.txt"},
		{name: "macOS", goos: "darwin", goarch: "arm64", wantArchive: "mestrion_1.2.3_darwin_arm64.tar.gz", wantChecksums: "mestrion_1.2.3_checksums.txt"},
		{name: "Windows", goos: "windows", goarch: "arm64", wantArchive: "mestrion_1.2.3_windows_arm64.zip", wantChecksums: "mestrion_1.2.3_checksums.txt"},
		{name: "unsupported OS", goos: "plan9", goarch: "amd64", wantErr: true},
		{name: "invalid tag", goos: "linux", goarch: "amd64", wantErr: true, tag: "../v1.2.3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tag := "v1.2.3"
			if tt.tag != "" {
				tag = tt.tag
			}
			archive, checksums, err := assetNames(tag, tt.goos, tt.goarch)
			if (err != nil) != tt.wantErr {
				t.Fatalf("assetNames() error = %v, wantErr %t", err, tt.wantErr)
			}
			if err == nil && (archive != tt.wantArchive || checksums != tt.wantChecksums) {
				t.Fatalf("assetNames() = %q, %q", archive, checksums)
			}
		})
	}
}

func TestVerifyChecksum(t *testing.T) {
	setUpdaterTestLanguage(t)
	archive := []byte("verified archive")
	sum := sha256.Sum256(archive)
	checksums := []byte(hex.EncodeToString(sum[:]) + "  mestrion_1.2.3_linux_amd64.tar.gz\n")
	if err := verifyChecksum("mestrion_1.2.3_linux_amd64.tar.gz", archive, checksums); err != nil {
		t.Fatalf("verifyChecksum() error = %v", err)
	}

	tests := []struct {
		name      string
		checksums []byte
	}{
		{name: "wrong hash", checksums: []byte(strings.Repeat("0", 64) + "  mestrion_1.2.3_linux_amd64.tar.gz\n")},
		{name: "missing asset", checksums: []byte(hex.EncodeToString(sum[:]) + "  other.tar.gz\n")},
		{name: "duplicate asset", checksums: []byte(fmt.Sprintf("%x  mestrion_1.2.3_linux_amd64.tar.gz\n%x  mestrion_1.2.3_linux_amd64.tar.gz\n", sum, sum))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := verifyChecksum("mestrion_1.2.3_linux_amd64.tar.gz", archive, tt.checksums); err == nil {
				t.Fatal("verifyChecksum() error = nil, want failure")
			}
		})
	}
}

func TestInstallReleaseVerifiesAndReplacesExecutable(t *testing.T) {
	setUpdaterTestLanguage(t)
	archiveName, checksumsName, archive := releaseFixture(t, runtime.GOOS, runtime.GOARCH, []byte("new executable"))
	release, server := serveReleaseAssets(t, "v2.0.0", archiveName, checksumsName, archive, validChecksums(archiveName, archive))
	defer server.Close()

	target := filepath.Join(t.TempDir(), "mestrion")
	if runtime.GOOS == "windows" {
		target += ".exe"
	}
	if err := os.WriteFile(target, []byte("old executable"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := installRelease(context.Background(), server.Client(), release, runtime.GOOS, runtime.GOARCH, target, server.Listener.Addr().String()); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new executable" {
		t.Fatalf("installed executable = %q, want new executable", got)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("installed permissions = %o, want 755", info.Mode().Perm())
	}
}

func TestInstallReleaseRejectsBadChecksumBeforeReplacement(t *testing.T) {
	setUpdaterTestLanguage(t)
	archiveName, checksumsName, archive := releaseFixture(t, runtime.GOOS, runtime.GOARCH, []byte("untrusted executable"))
	release, server := serveReleaseAssets(t, "v2.0.0", archiveName, checksumsName, archive, []byte(strings.Repeat("0", 64)+"  "+archiveName+"\n"))
	defer server.Close()

	target := filepath.Join(t.TempDir(), "mestrion")
	if err := os.WriteFile(target, []byte("known good executable"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := installRelease(context.Background(), server.Client(), release, runtime.GOOS, runtime.GOARCH, target, server.Listener.Addr().String())
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("installRelease() error = %v, want checksum failure", err)
	}
	got, readErr := os.ReadFile(target)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(got) != "known good executable" {
		t.Fatalf("executable changed after failed verification: %q", got)
	}
}

func TestAssetURLRejectsUntrustedURLs(t *testing.T) {
	setUpdaterTestLanguage(t)
	tests := []struct {
		name string
		url  string
	}{
		{name: "wrong host", url: "https://example.com/winstonajr/mestrion/releases/download/v1.2.3/asset"},
		{name: "insecure scheme", url: "http://github.com/winstonajr/mestrion/releases/download/v1.2.3/asset"},
		{name: "wrong path", url: "https://github.com/elsewhere/mestrion/releases/download/v1.2.3/asset"},
		{name: "query string", url: "https://github.com/winstonajr/mestrion/releases/download/v1.2.3/asset?redirect=elsewhere"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			release := Release{
				TagName: "v1.2.3",
				Assets:  []Asset{{Name: "asset", BrowserDownloadURL: tt.url}},
			}
			if _, err := assetURL(release, "asset", "github.com"); err == nil {
				t.Fatal("assetURL() error = nil, want rejection")
			}
		})
	}
}

func TestUpdateRedirectPolicy(t *testing.T) {
	tests := []struct {
		name    string
		address string
		wantErr bool
	}{
		{name: "github", address: "https://github.com/releases/download"},
		{name: "githubusercontent asset host", address: "https://release-assets.githubusercontent.com/download"},
		{name: "insecure scheme", address: "http://github.com/download", wantErr: true},
		{name: "lookalike host", address: "https://github.com.evil.example/download", wantErr: true},
		{name: "lookalike githubusercontent host", address: "https://githubusercontent.com.evil.example/download", wantErr: true},
		{name: "userinfo", address: "https://user@github.com/download", wantErr: true},
		{name: "nonstandard port", address: "https://github.com:444/download", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request, err := http.NewRequest(http.MethodGet, tt.address, nil)
			if err != nil {
				t.Fatal(err)
			}
			err = newHTTPClient().CheckRedirect(request, nil)
			if (err != nil) != tt.wantErr {
				t.Fatalf("redirect policy error = %v, wantErr %t", err, tt.wantErr)
			}
		})
	}
}

func TestExtractTarGzRejectsUnexpectedPath(t *testing.T) {
	setUpdaterTestLanguage(t)
	archive := makeTarGz(t, "../mestrion", []byte("unexpected"))
	if _, err := extractTarGz(archive, "mestrion/mestrion"); err == nil {
		t.Fatal("extractTarGz() error = nil, want missing executable")
	}
}

func TestExtractTarGzRejectsEmptyExecutable(t *testing.T) {
	setUpdaterTestLanguage(t)
	archive := makeTarGz(t, "mestrion/mestrion", nil)
	if _, err := extractTarGz(archive, "mestrion/mestrion"); err == nil || !strings.Contains(err.Error(), "empty executable") {
		t.Fatalf("extractTarGz() error = %v, want empty-executable error", err)
	}
}

func TestExtractZipRejectsDuplicateExecutable(t *testing.T) {
	setUpdaterTestLanguage(t)
	archive := makeZipEntries(t,
		[]string{"mestrion/mestrion.exe", "mestrion/mestrion.exe"},
		[][]byte{[]byte("first"), []byte("second")},
	)
	if _, err := extractZip(archive, "mestrion/mestrion.exe"); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("extractZip() error = %v, want duplicate-entry error", err)
	}
}

func releaseFixture(t *testing.T, goos, goarch string, binary []byte) (string, string, []byte) {
	t.Helper()
	archiveName, checksumsName, err := assetNames("v2.0.0", goos, goarch)
	if err != nil {
		t.Fatal(err)
	}
	var archive []byte
	if goos == "windows" {
		archive = makeZip(t, "mestrion/mestrion.exe", binary)
	} else {
		archive = makeTarGz(t, "mestrion/mestrion", binary)
	}
	return archiveName, checksumsName, archive
}

func serveReleaseAssets(t *testing.T, tag, archiveName, checksumsName string, archive, checksums []byte) (Release, *httptest.Server) {
	t.Helper()
	assets := map[string][]byte{
		"/winstonajr/mestrion/releases/download/" + tag + "/" + archiveName:   archive,
		"/winstonajr/mestrion/releases/download/" + tag + "/" + checksumsName: checksums,
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := assets[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	host := server.Listener.Addr().String()
	return Release{TagName: tag, Assets: []Asset{
		{Name: archiveName, BrowserDownloadURL: "https://" + host + "/winstonajr/mestrion/releases/download/" + tag + "/" + archiveName},
		{Name: checksumsName, BrowserDownloadURL: "https://" + host + "/winstonajr/mestrion/releases/download/" + tag + "/" + checksumsName},
	}}, server
}

func validChecksums(name string, data []byte) []byte {
	sum := sha256.Sum256(data)
	return []byte(fmt.Sprintf("%x  %s\n", sum, name))
}

func makeTarGz(t *testing.T, name string, data []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	compressed := gzip.NewWriter(&out)
	writer := tar.NewWriter(compressed)
	if err := writer.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(data)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func makeZip(t *testing.T, name string, data []byte) []byte {
	t.Helper()
	return makeZipEntries(t, []string{name}, [][]byte{data})
}

func makeZipEntries(t *testing.T, names []string, contents [][]byte) []byte {
	t.Helper()
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	for i, name := range names {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(0o755)
		entry, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(contents[i]); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func setUpdaterTestLanguage(t *testing.T) {
	t.Helper()
	if err := i18n.SetOverride("en"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := i18n.SetOverride(""); err != nil {
			t.Error(err)
		}
	})
}
