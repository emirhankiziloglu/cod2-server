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

// Team nations per map.
//
// Allied side: each stock map script hard-codes game["allies"] (Toujane:
// british). The stock game types accept american, british or russian
// there, so the panel overlays a copy of the map script with a different
// value.
//
// Axis side: the stock scripts only support a German Axis (the team-select
// menu name is built from both nations and only "...german" menus exist on
// players' PCs). game["axis"] therefore stays "german" and the patched map
// script adds game["panel_axis"] = <look>; _panel_fx.gsc and a few patched
// stock helpers then swap models, weapons, voices, icons, flags and the
// scoreboard (see scripts.go and fx/_panel_fx.gsc).
//
// "turkish" is a name, not a new asset set: Turks use American gear and
// voices, shown as TURKIYE in red on the scoreboard.

var AlliedNations = []string{"american", "british", "russian", "turkish"}
var AxisNations = []string{"german", "american", "british", "russian", "turkish"}

// lookOf maps a nation to the stock asset set it uses.
func lookOf(n string) string {
	if n == "turkish" {
		return "american"
	}
	return n
}

var alliesRe = regexp.MustCompile(`(game\["allies"\]\s*=\s*)"(american|british|russian)"`)

func inList(list []string, n string) bool {
	for _, x := range list {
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

// patchMapTeams sets the allied nation's asset set and records both chosen
// nations for _panel_fx.gsc. The cvars let the panel and tests see which
// copy was compiled: `rcon panel_allies` / `rcon panel_axis`.
func patchMapTeams(src []byte, allies, axis string) ([]byte, error) {
	if n := len(alliesRe.FindAllIndex(src, -1)); n != 1 {
		return nil, fmt.Errorf("harita betiğinde takım satırı bulunamadı (%d eşleşme)", n)
	}
	add := fmt.Sprintf(`; setCvar("panel_allies", "%s"); game["panel_allies_name"] = "%s"; game["panel_axis"] = "%s"; game["panel_axis_name"] = "%s"; setCvar("panel_axis", "%s")`,
		allies, allies, lookOf(axis), axis, axis)
	return alliesRe.ReplaceAll(src, []byte(`${1}"`+lookOf(allies)+`"`+add)), nil
}

// normalizeTeams keeps only real overrides (known map, valid nation,
// different from stock) and rejects maps where both sides would wear the
// same uniform.
func normalizeTeams(allies, axis map[string]string) (map[string]string, map[string]string, error) {
	outA, outX := map[string]string{}, map[string]string{}
	for id, n := range allies {
		m, ok := stockMap(id)
		if !ok || n == "" || n == m.Allies {
			continue
		}
		if !inList(AlliedNations, n) {
			return nil, nil, errors.New("Geçersiz müttefik takımı")
		}
		outA[id] = n
	}
	for id, n := range axis {
		if _, ok := stockMap(id); !ok || n == "" || n == "german" {
			continue
		}
		if !inList(AxisNations, n) {
			return nil, nil, errors.New("Geçersiz mihver takımı")
		}
		outX[id] = n
	}
	for _, m := range StockMaps {
		a, x := m.Allies, "german"
		if v, ok := outA[m.ID]; ok {
			a = v
		}
		if v, ok := outX[m.ID]; ok {
			x = v
		}
		if lookOf(a) == lookOf(x) {
			return nil, nil, fmt.Errorf("%s: iki taraf aynı üniformayı giyer (%s / %s), farklı uluslar seç", m.Name, a, x)
		}
	}
	return outA, outX, nil
}

// teamsFor returns the effective nations of a map and whether its script
// needs an overlay.
func (s *Settings) teamsFor(m MapInfo) (allies, axis string, patched bool) {
	allies, axis = m.Allies, "german"
	a, okA := s.Allies[m.ID]
	x, okX := s.Axis[m.ID]
	if okA {
		allies = a
	}
	if okX {
		axis = x
	}
	return allies, axis, okA || okX
}

// needsTeamLooks reports whether any map uses the Axis skin or a Turkish
// name, which needs the _panel_fx overlay even with all effects off.
func (s *Settings) needsTeamLooks() bool {
	if len(s.Axis) > 0 {
		return true
	}
	for _, n := range s.Allies {
		if n == "turkish" {
			return true
		}
	}
	return false
}
