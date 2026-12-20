package cli

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/winstonajr/mestrion/internal/i18n"
	"github.com/winstonajr/mestrion/internal/version"
)

func TestUpdateHelpDoesNotContactGitHub(t *testing.T) {
	setUpdateTestLanguage(t)
	originalArgs := os.Args
	os.Args = []string{"msn"}
	t.Cleanup(func() { os.Args = originalArgs })
	var out, errOut strings.Builder
	if err := runUpdate(context.Background(), []string{"-h"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errOut.String(), "installs the latest GitHub release") {
		t.Fatalf("update help = %q", errOut.String())
	}
	if !strings.Contains(errOut.String(), "Usage: msn update") {
		t.Fatalf("update help did not use invoked command name: %q", errOut.String())
	}
}

func TestRunUpdateReportsInstalledVersion(t *testing.T) {
	setUpdateTestLanguage(t)
	var out, errOut strings.Builder
	install := func(context.Context) (string, error) {
		return "v9.8.7", nil
	}
	if err := runUpdateWith(context.Background(), nil, &out, &errOut, install); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "v9.8.7") || !strings.Contains(out.String(), "Restart the app") {
		t.Fatalf("update output = %q", out.String())
	}
}

func TestRunUpdateReportsCurrentVersion(t *testing.T) {
	setUpdateTestLanguage(t)
	var out, errOut strings.Builder
	install := func(context.Context) (string, error) {
		return "", nil
	}
	if err := runUpdateWith(context.Background(), nil, &out, &errOut, install); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "is up to date") {
		t.Fatalf("update output = %q", out.String())
	}
}

func TestRunUpdateReturnsInstallError(t *testing.T) {
	setUpdateTestLanguage(t)
	var out, errOut strings.Builder
	wantErr := errors.New("permission denied")
	install := func(context.Context) (string, error) {
		return "", wantErr
	}
	if err := runUpdateWith(context.Background(), nil, &out, &errOut, install); !errors.Is(err, wantErr) {
		t.Fatalf("runUpdateWith() error = %v, want %v", err, wantErr)
	}
}

func TestIsNewerRelease(t *testing.T) {
	tests := []struct {
		name    string
		latest  string
		current string
		want    bool
	}{
		{"new patch", "v1.2.4", "v1.2.3", true},
		{"new major", "v2.0.0", "v1.9.9", true},
		{"same version", "v1.2.3", "1.2.3", false},
		{"older release", "v1.2.2", "v1.2.3", false},
		{"stable after prerelease", "v1.2.3", "v1.2.3-rc.1", true},
		{"newer prerelease", "v1.2.3-rc.2", "v1.2.3-rc.1", true},
		{"numeric prerelease ordering", "v1.2.3-rc.10", "v1.2.3-rc.2", true},
		{"large numeric prerelease ordering", "v1.2.3-rc.18446744073709551616", "v1.2.3-rc.9", true},
		{"older prerelease", "v1.2.3-alpha", "v1.2.3-beta", false},
		{"development build", "v1.2.3", "dev", true},
		{"invalid latest tag", "not-a-version", "v1.2.3", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isNewerRelease(tc.latest, tc.current); got != tc.want {
				t.Fatalf("isNewerRelease(%q, %q) = %t, want %t", tc.latest, tc.current, got, tc.want)
			}
		})
	}
}

func TestAutomaticUpdateCheckCanBeDisabled(t *testing.T) {
	for _, value := range []string{"1", "true", "yes", "on"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("MESTRION_NO_UPDATE", value)
			if check := automaticUpdateCheck(); check != nil {
				t.Fatal("automatic update check should be disabled")
			}
		})
	}
	t.Setenv("MESTRION_NO_UPDATE", "0")
	if check := automaticUpdateCheck(); check == nil {
		t.Fatal("automatic update check should be enabled")
	}
}

func TestAutomaticUpdateCheckSkipsNonReleaseBuilds(t *testing.T) {
	setUpdateTestLanguage(t)
	originalVersion := version.Version
	version.Version = "v0.5.0-1-gabcdef0"
	t.Cleanup(func() { version.Version = originalVersion })

	check := automaticUpdateCheck()
	if check == nil {
		t.Fatal("automaticUpdateCheck() = nil, want callback")
	}
	latest, err := check(context.Background())
	if err != nil || latest != "" {
		t.Fatalf("check() = %q, %v; want empty version and no error", latest, err)
	}
}

func TestIsStableReleaseVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    bool
	}{
		{name: "stable tag", version: "v1.2.3", want: true},
		{name: "development build", version: "v1.2.3-1-gabcdef0"},
		{name: "prerelease", version: "v1.2.3-rc.1"},
		{name: "invalid", version: "dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isStableReleaseVersion(tt.version); got != tt.want {
				t.Fatalf("isStableReleaseVersion(%q) = %t, want %t", tt.version, got, tt.want)
			}
		})
	}
}

func setUpdateTestLanguage(t *testing.T) {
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
