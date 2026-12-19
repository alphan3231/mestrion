package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/winstonajr/mestrion/internal/i18n"
	"github.com/winstonajr/mestrion/internal/version"
)

const latestReleaseAPI = "https://api.github.com/repos/winstonajr/mestrion/releases/latest"

type githubRelease struct {
	TagName string `json:"tag_name"`
}

func runUpdate(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	name := filepath.Base(os.Args[0])
	if name == "" || name == "." {
		name = "mestrion"
	}
	fs := flag.NewFlagSet(name+" update", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var usageErr error
	fs.Usage = func() {
		_, usageErr = fmt.Fprint(stderr, i18n.T("Usage: ", "Uso: "), name, i18n.T(
			" update\nChecks the latest GitHub release and prints instructions for checksum-verifying installers.\n",
			" update\nVerifica a última release do GitHub e mostra instruções para instaladores que conferem checksums.\n",
		))
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return usageErr
		}
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf(i18n.T("unexpected update argument: %q", "argumento inesperado para update: %q"), fs.Arg(0))
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tag, err := fetchLatestRelease(ctx, http.DefaultClient, latestReleaseAPI)
	if err != nil {
		return err
	}

	latest := strings.TrimPrefix(tag, "v")
	current := strings.TrimPrefix(version.Version, "v")
	if latest == current {
		return writeOutputLine(stdout, i18n.F("Mestrion %s is up to date.", "O Mestrion %s está atualizado.", version.Version))
	}

	if err := writeOutputLine(stdout, i18n.F("Latest release: %s (current version: %s).",
		"Última release: %s (versão atual: %s).",
		tag, version.Version)); err != nil {
		return err
	}
	if err := writeOutputLine(stdout, "https://github.com/winstonajr/mestrion/releases/latest"); err != nil {
		return err
	}
	return writeOutputLine(stdout, i18n.T(
		"Install with install.sh on Linux/macOS/WSL or install.ps1 on Windows; both verify SHA-256 checksums.",
		"Instale com install.sh no Linux/macOS/WSL ou install.ps1 no Windows; ambos verificam checksums SHA-256.",
	))
}

func fetchLatestRelease(ctx context.Context, client *http.Client, endpoint string) (tag string, retErr error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", fmt.Errorf(i18n.T("create release request: %w", "criar solicitação da release: %w"), err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "mestrion-update-check")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf(i18n.T("check latest release: %w", "verificar última release: %w"), err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf(i18n.T("close release response: %w", "fechar resposta da release: %w"), err))
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf(i18n.T("GitHub release check returned HTTP %d", "a verificação da release no GitHub retornou HTTP %d"), resp.StatusCode)
	}
	var release githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&release); err != nil {
		return "", fmt.Errorf(i18n.T("decode release response: %w", "interpretar resposta da release: %w"), err)
	}
	if strings.TrimSpace(release.TagName) == "" {
		return "", errors.New(i18n.T("GitHub returned an empty release tag", "o GitHub retornou uma tag de release vazia"))
	}
	return release.TagName, nil
}

func automaticUpdateCheck() func(context.Context) (string, error) {
	if updateChecksDisabled() {
		return nil
	}
	return checkForUpdate
}

func updateChecksDisabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MESTRION_NO_UPDATE"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func checkForUpdate(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tag, err := fetchLatestRelease(ctx, http.DefaultClient, latestReleaseAPI)
	if err != nil {
		return "", err
	}
	if !isNewerRelease(tag, version.Version) {
		return "", nil
	}
	return tag, nil
}

type releaseVersion struct {
	core          [3]uint64
	prerelease    []string
	hasPrerelease bool
}

func isNewerRelease(latest, current string) bool {
	latestVersion, ok := parseReleaseVersion(latest)
	if !ok {
		return false
	}
	currentVersion, ok := parseReleaseVersion(current)
	if !ok {
		return true
	}
	for i := range latestVersion.core {
		if latestVersion.core[i] != currentVersion.core[i] {
			return latestVersion.core[i] > currentVersion.core[i]
		}
	}
	switch {
	case !latestVersion.hasPrerelease && currentVersion.hasPrerelease:
		return true
	case latestVersion.hasPrerelease && !currentVersion.hasPrerelease:
		return false
	case !latestVersion.hasPrerelease:
		return false
	}
	return comparePrerelease(latestVersion.prerelease, currentVersion.prerelease) > 0
}

func parseReleaseVersion(value string) (releaseVersion, bool) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "v")
	if value == "" {
		return releaseVersion{}, false
	}
	value, _, _ = strings.Cut(value, "+")
	coreText, prereleaseText, hasPrerelease := strings.Cut(value, "-")
	core := strings.Split(coreText, ".")
	if len(core) != 3 {
		return releaseVersion{}, false
	}
	parsed := releaseVersion{hasPrerelease: hasPrerelease}
	for i, part := range core {
		if part == "" || (len(part) > 1 && part[0] == '0') {
			return releaseVersion{}, false
		}
		number, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return releaseVersion{}, false
		}
		parsed.core[i] = number
	}
	if hasPrerelease {
		parsed.prerelease = strings.Split(prereleaseText, ".")
		for _, identifier := range parsed.prerelease {
			if identifier == "" {
				return releaseVersion{}, false
			}
			numeric := true
			for _, r := range identifier {
				if !validPrereleaseRune(r) {
					return releaseVersion{}, false
				}
				if r < '0' || r > '9' {
					numeric = false
				}
			}
			if numeric && len(identifier) > 1 && identifier[0] == '0' {
				return releaseVersion{}, false
			}
		}
	}
	return parsed, true
}

func validPrereleaseRune(r rune) bool {
	return r == '-' || (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
}

func comparePrerelease(a, b []string) int {
	for i := 0; i < min(len(a), len(b)); i++ {
		aNumeric, bNumeric := numericIdentifier(a[i]), numericIdentifier(b[i])
		switch {
		case aNumeric && bNumeric && a[i] != b[i]:
			if len(a[i]) > len(b[i]) || (len(a[i]) == len(b[i]) && a[i] > b[i]) {
				return 1
			}
			return -1
		case aNumeric && !bNumeric:
			return -1
		case !aNumeric && bNumeric:
			return 1
		case !aNumeric && !bNumeric && a[i] != b[i]:
			if a[i] > b[i] {
				return 1
			}
			return -1
		}
	}
	if len(a) > len(b) {
		return 1
	}
	if len(a) < len(b) {
		return -1
	}
	return 0
}

func numericIdentifier(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
