package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/winstonajr/mestrion/internal/i18n"
	"github.com/winstonajr/mestrion/internal/updater"
	"github.com/winstonajr/mestrion/internal/version"
)

func runUpdate(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	return runUpdateWith(ctx, args, stdout, stderr, updateCurrentBinary)
}

func runUpdateWith(ctx context.Context, args []string, stdout, stderr io.Writer, install func(context.Context) (string, error)) error {
	name := filepath.Base(os.Args[0])
	if name == "" || name == "." {
		name = "mestrion"
	}
	fs := flag.NewFlagSet(name+" update", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var usageErr error
	fs.Usage = func() {
		_, usageErr = fmt.Fprint(stderr, i18n.T("Usage: ", "Uso: "), name, i18n.T(
			" update\nChecks for and installs the latest GitHub release.\n",
			" update\nVerifica e instala a última release do GitHub.\n",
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

	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	tag, err := install(ctx)
	if err != nil {
		return err
	}
	if tag == "" {
		return writeOutputLine(stdout, i18n.F("Mestrion %s is up to date.", "O Mestrion %s está atualizado.", version.Version))
	}

	return writeOutputLine(stdout, i18n.F(
		"Mestrion %s was updated. Restart the app to use the new version.",
		"O Mestrion %s foi atualizado. Reinicie o aplicativo para usar a nova versão.",
		tag,
	))
}

func updateCurrentBinary(ctx context.Context) (string, error) {
	if !isStableReleaseVersion(version.Version) {
		return "", errors.New(i18n.T(
			"this build cannot update itself; install an official stable release first",
			"esta compilação não pode se atualizar; instale uma release estável oficial primeiro",
		))
	}
	return installLatestRelease(ctx)
}

func installLatestRelease(ctx context.Context) (string, error) {
	release, err := updater.Latest(ctx)
	if err != nil {
		return "", err
	}
	if !isStableReleaseVersion(release.TagName) {
		return "", fmt.Errorf(i18n.T("GitHub returned an invalid release tag: %q", "o GitHub retornou uma tag de release inválida: %q"), release.TagName)
	}
	if !isNewerRelease(release.TagName, version.Version) {
		return "", nil
	}
	if err := updater.Install(ctx, release); err != nil {
		return "", err
	}
	return release.TagName, nil
}

func automaticUpdateCheck() func(context.Context) (string, error) {
	if updateChecksDisabled() {
		return nil
	}
	return func(ctx context.Context) (string, error) {
		if !isStableReleaseVersion(version.Version) {
			return "", nil
		}
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		return installLatestRelease(ctx)
	}
}

func isStableReleaseVersion(value string) bool {
	parsed, ok := parseReleaseVersion(value)
	return ok && !parsed.hasPrerelease
}

func updateChecksDisabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MESTRION_NO_UPDATE"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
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
