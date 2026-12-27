package filesystem

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fakeSteam makes a Steam folder with Counter-Strike: Source installed
func fakeSteam(t *testing.T) (steamDir, cstrike string) {
	steamDir = t.TempDir()
	writeFile(t, filepath.Join(steamDir, "steamapps", "appmanifest_240.acf"),
		`"AppState" { "appid" "240" "name" "Counter-Strike: Source" "installdir" "Counter-Strike Source" }`)
	cstrike = filepath.Join(steamDir, "steamapps", "common", "Counter-Strike Source", "cstrike")
	writeFile(t, filepath.Join(cstrike, "gameinfo.txt"),
		`"GameInfo" { game "Counter-Strike Source" FileSystem { SteamAppId 240 } }`)
	return steamDir, cstrike
}

func TestResolveGameDir(t *testing.T) {
	steamDir, cstrike := fakeSteam(t)
	found := func() (string, error) { return steamDir, nil }
	notFound := func() (string, error) { return "", errors.New("no Steam") }

	for _, tc := range []struct {
		name, game string
		findSteam  func() (string, error)
		want       string // the directory, or a substring of the error
		wantErr    bool
	}{
		{"path", cstrike, notFound, cstrike, false},
		{"directory name", "cstrike", found, cstrike, false},
		{"directory name, any case", "CSTRIKE", found, cstrike, false},
		{"app id", "240", found, cstrike, false},
		{"missing path", filepath.Join(steamDir, "nope"), found, "does not exist", true},
		{"not installed", "tf", found, `"tf" is not a directory or an installed game. Installed games: cstrike (Counter-Strike Source)`, true},
		{"no Steam", "cstrike", notFound, "cannot be looked up as an installed game: no Steam", true},
		{"nothing given", "", found, "no game given. Installed games: cstrike (Counter-Strike Source)", true},
		{"nothing given, no Steam", "", notFound, "no game given", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveGameDir(tc.game, tc.findSteam)
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("got %q, %v; want an error containing %q", got, err, tc.want)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Errorf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}
