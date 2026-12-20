package updater

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/winstonajr/mestrion/internal/i18n"
)

const (
	latestReleaseAPI = "https://api.github.com/repos/winstonajr/mestrion/releases/latest"
	releaseAssetHost = "github.com"
	maxMetadataSize  = 1 << 20
	maxChecksumSize  = 1 << 20
	maxArchiveSize   = 64 << 20
	maxBinarySize    = 64 << 20
)

type Release struct {
	TagName string  `json:"tag_name"`
	Assets  []Asset `json:"assets"`
}

type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func Latest(ctx context.Context) (Release, error) {
	return fetchLatest(ctx, newHTTPClient(), latestReleaseAPI)
}

func Install(ctx context.Context, release Release) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf(i18n.T("locate current executable: %w", "localizar o executável atual: %w"), err)
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return fmt.Errorf(i18n.T("resolve current executable path: %w", "resolver o caminho do executável atual: %w"), err)
	}
	return installRelease(ctx, newHTTPClient(), release, runtime.GOOS, runtime.GOARCH, executable, releaseAssetHost)
}

func fetchLatest(ctx context.Context, client *http.Client, endpoint string) (release Release, retErr error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Release{}, fmt.Errorf(i18n.T("create release request: %w", "criar solicitação da release: %w"), err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "mestrion-updater")

	resp, err := client.Do(req)
	if err != nil {
		return Release{}, fmt.Errorf(i18n.T("check latest release: %w", "verificar última release: %w"), err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf(i18n.T("close release response: %w", "fechar resposta da release: %w"), err))
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf(i18n.T("GitHub release check returned HTTP %d", "a verificação da release no GitHub retornou HTTP %d"), resp.StatusCode)
	}
	body, err := readLimited(resp.Body, maxMetadataSize)
	if err != nil {
		return Release{}, fmt.Errorf(i18n.T("read release metadata: %w", "ler metadados da release: %w"), err)
	}
	if err := json.Unmarshal(body, &release); err != nil {
		return Release{}, fmt.Errorf(i18n.T("decode release response: %w", "interpretar resposta da release: %w"), err)
	}
	if strings.TrimSpace(release.TagName) == "" {
		return Release{}, errors.New(i18n.T("GitHub returned an empty release tag", "o GitHub retornou uma tag de release vazia"))
	}
	return release, nil
}

func installRelease(ctx context.Context, client *http.Client, release Release, goos, goarch, executable, allowedHost string) error {
	archiveName, checksumsName, err := assetNames(release.TagName, goos, goarch)
	if err != nil {
		return err
	}
	archiveURL, err := assetURL(release, archiveName, allowedHost)
	if err != nil {
		return err
	}
	checksumsURL, err := assetURL(release, checksumsName, allowedHost)
	if err != nil {
		return err
	}

	checksums, err := download(ctx, client, checksumsURL, maxChecksumSize)
	if err != nil {
		return fmt.Errorf(i18n.T("download release checksums: %w", "baixar checksums da release: %w"), err)
	}
	archive, err := download(ctx, client, archiveURL, maxArchiveSize)
	if err != nil {
		return fmt.Errorf(i18n.T("download release archive: %w", "baixar arquivo da release: %w"), err)
	}
	if err := verifyChecksum(archiveName, archive, checksums); err != nil {
		return err
	}
	binary, err := extractBinary(archive, goos)
	if err != nil {
		return err
	}
	if err := replaceExecutable(executable, binary); err != nil {
		return fmt.Errorf(i18n.T("install updated executable: %w", "instalar o executável atualizado: %w"), err)
	}
	return nil
}

func assetNames(tag, goos, goarch string) (archive, checksums string, err error) {
	version := strings.TrimPrefix(tag, "v")
	if version == "" || strings.ContainsAny(version, `/\`) {
		return "", "", errors.New(i18n.T("invalid release tag for update assets", "tag de release inválida para os arquivos de atualização"))
	}
	checksums = "mestrion_" + version + "_checksums.txt"
	switch goos {
	case "linux", "darwin":
		archive = fmt.Sprintf("mestrion_%s_%s_%s.tar.gz", version, goos, goarch)
	case "windows":
		archive = fmt.Sprintf("mestrion_%s_%s_%s.zip", version, goos, goarch)
	default:
		return "", "", fmt.Errorf(i18n.T("automatic updates are not supported on %s", "atualizações automáticas não são compatíveis com %s"), goos)
	}
	return archive, checksums, nil
}

func assetURL(release Release, name, allowedHost string) (string, error) {
	for _, asset := range release.Assets {
		if asset.Name != name {
			continue
		}
		parsed, err := url.Parse(asset.BrowserDownloadURL)
		if err != nil || parsed.Scheme != "https" || parsed.Host != allowedHost ||
			parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return "", fmt.Errorf(i18n.T("release asset %q has an untrusted download URL", "o arquivo %q da release tem uma URL de download não confiável"), name)
		}
		expectedPath := "/winstonajr/mestrion/releases/download/" + release.TagName + "/" + name
		if parsed.EscapedPath() != expectedPath {
			return "", fmt.Errorf(i18n.T("release asset %q has an unexpected download path", "o arquivo %q da release tem um caminho de download inesperado"), name)
		}
		return parsed.String(), nil
	}
	return "", fmt.Errorf(i18n.T("release %s is missing asset %q", "a release %s não contém o arquivo %q"), release.TagName, name)
}

func download(ctx context.Context, client *http.Client, address string, limit int64) (data []byte, retErr error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf(i18n.T("create asset request: %w", "criar solicitação do arquivo: %w"), err)
	}
	req.Header.Set("User-Agent", "mestrion-updater")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf(i18n.T("request release asset: %w", "solicitar arquivo da release: %w"), err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf(i18n.T("close release asset response: %w", "fechar resposta do arquivo da release: %w"), err))
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(i18n.T("release asset returned HTTP %d", "o arquivo da release retornou HTTP %d"), resp.StatusCode)
	}
	return readLimited(resp.Body, limit)
}

func readLimited(reader io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf(i18n.T("response exceeds the %d-byte limit", "a resposta excede o limite de %d bytes"), limit)
	}
	return data, nil
}

func verifyChecksum(name string, archive, checksums []byte) error {
	scanner := bufio.NewScanner(bytes.NewReader(checksums))
	scanner.Buffer(make([]byte, 1024), maxChecksumSize)
	var expected string
	found := false
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 || strings.TrimPrefix(fields[1], "*") != name {
			continue
		}
		if found {
			return fmt.Errorf(i18n.T("checksums contain duplicate entries for %q", "o arquivo de checksums contém entradas duplicadas para %q"), name)
		}
		found = true
		expected = fields[0]
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf(i18n.T("read release checksums: %w", "ler checksums da release: %w"), err)
	}
	if !found {
		return fmt.Errorf(i18n.T("checksum for %q was not found", "checksum de %q não encontrado"), name)
	}
	expectedBytes, err := hex.DecodeString(expected)
	if err != nil || len(expectedBytes) != sha256.Size {
		return fmt.Errorf(i18n.T("checksum for %q is invalid", "checksum de %q é inválido"), name)
	}
	actual := sha256.Sum256(archive)
	if !bytes.Equal(actual[:], expectedBytes) {
		return fmt.Errorf(i18n.T("SHA-256 checksum mismatch for %q", "checksum SHA-256 inválido para %q"), name)
	}
	return nil
}

func extractBinary(archive []byte, goos string) ([]byte, error) {
	switch goos {
	case "windows":
		return extractZip(archive, "mestrion/mestrion.exe")
	case "linux", "darwin":
		return extractTarGz(archive, "mestrion/mestrion")
	default:
		return nil, fmt.Errorf(i18n.T("automatic updates are not supported on %s", "atualizações automáticas não são compatíveis com %s"), goos)
	}
}

func extractZip(archive []byte, wanted string) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf(i18n.T("open update archive: %w", "abrir arquivo de atualização: %w"), err)
	}
	var executable *zip.File
	for _, file := range reader.File {
		if file.Name != wanted {
			continue
		}
		if executable != nil {
			return nil, errors.New(i18n.T("update archive contains duplicate executable entries", "o arquivo de atualização contém entradas de executável duplicadas"))
		}
		executable = file
	}
	if executable == nil {
		return nil, errors.New(i18n.T("update archive does not contain mestrion/mestrion.exe", "o arquivo de atualização não contém mestrion/mestrion.exe"))
	}
	if !executable.Mode().IsRegular() || executable.UncompressedSize64 > maxBinarySize {
		return nil, errors.New(i18n.T("update archive contains an invalid executable entry", "o arquivo de atualização contém uma entrada de executável inválida"))
	}
	return readZipFile(executable)
}

func readZipFile(file *zip.File) (content []byte, retErr error) {
	reader, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf(i18n.T("open executable in update archive: %w", "abrir executável no arquivo de atualização: %w"), err)
	}
	defer func() {
		if err := reader.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf(i18n.T("close executable in update archive: %w", "fechar executável no arquivo de atualização: %w"), err))
		}
	}()
	content, err = readLimited(reader, maxBinarySize)
	if err != nil {
		return nil, fmt.Errorf(i18n.T("read executable in update archive: %w", "ler executável no arquivo de atualização: %w"), err)
	}
	if len(content) == 0 {
		return nil, errors.New(i18n.T("update archive contains an empty executable", "o arquivo de atualização contém um executável vazio"))
	}
	return content, nil
}

func extractTarGz(archive []byte, wanted string) (content []byte, retErr error) {
	compressed, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf(i18n.T("open update archive: %w", "abrir arquivo de atualização: %w"), err)
	}
	defer func() {
		if err := compressed.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf(i18n.T("close update archive: %w", "fechar arquivo de atualização: %w"), err))
		}
	}()
	reader := tar.NewReader(compressed)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf(i18n.T("read update archive: %w", "ler arquivo de atualização: %w"), err)
		}
		if header.Name != wanted {
			continue
		}
		if header.Typeflag != tar.TypeReg ||
			header.Size < 0 || header.Size > maxBinarySize {
			return nil, errors.New(i18n.T("update archive contains an invalid executable entry", "o arquivo de atualização contém uma entrada de executável inválida"))
		}
		content, err := readLimited(reader, maxBinarySize)
		if err != nil {
			return nil, fmt.Errorf(i18n.T("read executable in update archive: %w", "ler executável no arquivo de atualização: %w"), err)
		}
		if int64(len(content)) != header.Size {
			return nil, errors.New(i18n.T("executable in update archive is truncated", "o executável no arquivo de atualização está truncado"))
		}
		if len(content) == 0 {
			return nil, errors.New(i18n.T("update archive contains an empty executable", "o arquivo de atualização contém um executável vazio"))
		}
		if content, err = uniqueTarExecutable(reader, wanted, content); err != nil {
			return nil, err
		}
		return content, nil
	}
	return nil, errors.New(i18n.T("update archive does not contain mestrion/mestrion", "o arquivo de atualização não contém mestrion/mestrion"))
}

func uniqueTarExecutable(reader *tar.Reader, wanted string, content []byte) ([]byte, error) {
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return content, nil
		}
		if err != nil {
			return nil, fmt.Errorf(i18n.T("read update archive: %w", "ler arquivo de atualização: %w"), err)
		}
		if header.Name == wanted {
			return nil, errors.New(i18n.T("update archive contains duplicate executable entries", "o arquivo de atualização contém entradas de executável duplicadas"))
		}
	}
}

func replaceExecutable(target string, binary []byte) (retErr error) {
	info, err := os.Stat(target)
	if err != nil {
		return fmt.Errorf(i18n.T("stat current executable: %w", "consultar o executável atual: %w"), err)
	}
	if !info.Mode().IsRegular() {
		return errors.New(i18n.T("current executable is not a regular file", "o executável atual não é um arquivo regular"))
	}
	dir := filepath.Dir(target)
	name := filepath.Base(target)
	temp, err := os.CreateTemp(dir, "."+name+".update-*")
	if err != nil {
		return fmt.Errorf(i18n.T("create update file beside executable: %w", "criar arquivo de atualização ao lado do executável: %w"), err)
	}
	tempPath := temp.Name()
	defer func() {
		if err := os.Remove(tempPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			retErr = errors.Join(retErr, fmt.Errorf(i18n.T("remove temporary update file: %w", "remover arquivo temporário de atualização: %w"), err))
		}
	}()
	if err := temp.Chmod(info.Mode().Perm()); err != nil {
		_ = temp.Close()
		return fmt.Errorf(i18n.T("set updated executable permissions: %w", "definir permissões do executável atualizado: %w"), err)
	}
	if _, err := temp.Write(binary); err != nil {
		_ = temp.Close()
		return fmt.Errorf(i18n.T("write updated executable: %w", "gravar executável atualizado: %w"), err)
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return fmt.Errorf(i18n.T("sync updated executable: %w", "sincronizar executável atualizado: %w"), err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf(i18n.T("close updated executable: %w", "fechar executável atualizado: %w"), err)
	}

	backupPath := tempPath + ".old"
	if err := os.Rename(target, backupPath); err != nil {
		return fmt.Errorf(i18n.T("move current executable aside: %w", "mover o executável atual temporariamente: %w"), err)
	}
	if err := os.Rename(tempPath, target); err != nil {
		rollbackErr := os.Rename(backupPath, target)
		if rollbackErr != nil {
			return errors.Join(
				fmt.Errorf(i18n.T("install new executable: %w", "instalar novo executável: %w"), err),
				fmt.Errorf(i18n.T("restore previous executable: %w", "restaurar executável anterior: %w"), rollbackErr),
			)
		}
		return fmt.Errorf(i18n.T("install new executable: %w", "instalar novo executável: %w"), err)
	}
	if err := os.Remove(backupPath); err != nil {
		return fmt.Errorf(i18n.T("updated executable but could not remove previous version: %w", "executável atualizado, mas não foi possível remover a versão anterior: %w"), err)
	}
	return nil
}

func newHTTPClient() *http.Client {
	return &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New(i18n.T("too many redirects while downloading an update", "redirecionamentos demais ao baixar uma atualização"))
			}
			if req.URL.Scheme != "https" || req.URL.User != nil || !trustedRedirectHost(req.URL.Hostname()) ||
				(req.URL.Port() != "" && req.URL.Port() != "443") {
				return errors.New(i18n.T("refusing an untrusted update download redirect", "redirecionamento não confiável de download recusado"))
			}
			return nil
		},
	}
}

func trustedRedirectHost(host string) bool {
	host = strings.ToLower(host)
	return host == "github.com" || strings.HasSuffix(host, ".githubusercontent.com")
}
