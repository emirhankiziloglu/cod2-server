package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Allied team per map.
//
// Each stock map script (maps/mp/<map>.gsc) hard-codes its allied nation,
// e.g. Toujane: game["allies"] = "british". The stock gametypes only offer a
// global override (scr_allies), so a per-map choice is done by overlaying a
// patched copy of that one map script (see scripts.go). Scripts run only on
// the server, so clients need nothing; the models, flags and voices of every
// nation ship in the stock iwds.

var AlliedNations = []string{"american", "british", "russian"}

var alliesRe = regexp.MustCompile(`(game\["allies"\]\s*=\s*)"(american|british|russian)"`)

func validNation(n string) bool {
	for _, x := range AlliedNations {
		if x == n {
			return true
		}
	}
	return false
}

func stockMap(id string) (MapInfo, bool) {
	for _, m := range StockMaps {
		if m.ID == id {
			return m, true
		}
	}
	return MapInfo{}, false
}

// readStockScript returns a file (e.g. "maps/mp/mp_toujane.gsc") from the
// iwd that wins in the engine's search order (alphabetically last iwd
// containing it).
func readStockScript(gameDir, name string) ([]byte, error) {
	iwds, err := filepath.Glob(filepath.Join(gameDir, "*.iwd"))
	if err != nil || len(iwds) == 0 {
		return nil, fmt.Errorf("oyun dosyaları bulunamadı (%s)", gameDir)
	}
	sort.Strings(iwds)
	for i := len(iwds) - 1; i >= 0; i-- {
		z, err := zip.OpenReader(iwds[i])
		if err != nil {
			continue
		}
		for _, f := range z.File {
			if !strings.EqualFold(f.Name, name) {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				z.Close()
				return nil, err
			}
			b, err := io.ReadAll(io.LimitReader(rc, 1<<20))
			rc.Close()
			z.Close()
			return b, err
		}
		z.Close()
	}
	return nil, fmt.Errorf("%s oyun dosyalarında yok", name)
}

func patchAllies(src []byte, nation string) ([]byte, error) {
	if n := len(alliesRe.FindAllIndex(src, -1)); n != 1 {
		return nil, fmt.Errorf("harita betiğinde takım satırı bulunamadı (%d eşleşme)", n)
	}
	// The extra cvar lets the panel (and tests) see that this copy, not
	// the iwd one, was compiled: `rcon panel_allies`.
	return alliesRe.ReplaceAll(src, []byte(`${1}"`+nation+`"; setCvar("panel_allies", "`+nation+`")`)), nil
}

// normalizeAllies keeps only real overrides (known map, valid nation,
// different from the map's own nation).
func normalizeAllies(in map[string]string) (map[string]string, error) {
	out := map[string]string{}
	for id, n := range in {
		m, ok := stockMap(id)
		if !ok {
			continue
		}
		if n == "" || n == m.Allies {
			continue
		}
		if !validNation(n) {
			return nil, errors.New("Geçersiz takım seçimi")
		}
		out[id] = n
	}
	return out, nil
}
