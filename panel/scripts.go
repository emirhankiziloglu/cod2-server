package main

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Server-side script overlay.
//
// The game server searches fs_homepath (/config/main) before the iwd files,
// so a loose maps/mp/... .gsc there replaces the stock script on the next
// map load. The panel manages two kinds of overlay files:
//   - map scripts with a different allied nation (teams.go)
//   - the five stock game types with three one-line hooks into
//     _panel_fx.gsc (hit feedback and kill callouts, fx/_panel_fx.gsc)
// Stock scripts are read from the server's own iwds at runtime, so no game
// script is stored in this repository. Every file the panel writes starts
// with overrideMarker; files without it are never touched.

//go:embed fx/_panel_fx.gsc
var panelFxScript []byte

const overrideMarker = "// cod2panel: generated override"

var fxGametypes = []string{"ctf", "tdm", "sd", "hq", "dm"}

const fxScriptPath = "maps/mp/gametypes/_panel_fx.gsc"

// Each hook must match exactly once in every stock game type. The new text
// stays on the same line so script error line numbers still match stock.
type hook struct {
	re   *regexp.Regexp
	repl string
}

func literalHook(old, add string) hook {
	return hook{regexp.MustCompile(regexp.QuoteMeta(old)), strings.ReplaceAll(old+add, "$", "$$")}
}

var fxHooks = []hook{
	literalHook(`thread maps\mp\gametypes\_damagefeedback::init();`,
		` thread maps\mp\gametypes\_panel_fx::init();`),
	{regexp.MustCompile(regexp.QuoteMeta(`eAttacker thread maps\mp\gametypes\_damagefeedback::updateDamageFeedback();`)),
		`eAttacker thread maps\mp\gametypes\_panel_fx::damageFeedback(self, sHitLoc, sMeansOfDeath);`},
	literalHook(`obituary(self, attacker, sWeapon, sMeansOfDeath);`,
		` level thread maps\mp\gametypes\_panel_fx::onPlayerKilled(self, attacker, sMeansOfDeath);`),
	{regexp.MustCompile(`(?m)^endMap\(\)(\r?\n)\{`),
		`endMap()${1}{ level thread maps\mp\gametypes\_panel_fx::onMatchEnd();`},
}

func patchGametype(src []byte) ([]byte, error) {
	out := src
	for _, h := range fxHooks {
		if n := len(h.re.FindAllIndex(out, -1)); n != 1 {
			return nil, fmt.Errorf("kanca satırı %d kez bulundu: %s", n, h.re)
		}
		out = h.re.ReplaceAll(out, []byte(h.repl))
	}
	return out, nil
}

func withMarker(what string, body []byte) []byte {
	h := fmt.Sprintf("%s (%s). Change it in the web panel, not here.\n", overrideMarker, what)
	return append([]byte(h), body...)
}

// desiredScripts returns the overlay files the settings call for, keyed by
// path relative to fs_homepath/main.
func desiredScripts(gameDir string, s *Settings) (map[string][]byte, []error) {
	want := map[string][]byte{}
	var errs []error
	for id, nation := range s.Allies {
		p := "maps/mp/" + id + ".gsc"
		src, err := readStockScript(gameDir, p)
		if err == nil {
			src, err = patchAllies(src, nation)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s takımı: %w", id, err))
			continue
		}
		want[p] = withMarker("allies="+nation, src)
	}
	if s.FxHits || s.FxAnnounce || s.FxAwards {
		fx := map[string][]byte{fxScriptPath: withMarker("hit feedback", panelFxScript)}
		var fxErr error
		for _, g := range fxGametypes {
			p := "maps/mp/gametypes/" + g + ".gsc"
			src, err := readStockScript(gameDir, p)
			if err == nil {
				src, err = patchGametype(src)
			}
			if err != nil {
				fxErr = fmt.Errorf("vuruş efektleri (%s): %w", g, err)
				break
			}
			fx[p] = withMarker("hit feedback hooks", src)
		}
		// All or nothing: a hooked game type without its target script
		// would stop the map from loading.
		if fxErr != nil {
			errs = append(errs, fxErr)
		} else {
			for p, b := range fx {
				want[p] = b
			}
		}
	}
	return want, errs
}

// managedPaths lists every file the panel may write, in install order:
// _panel_fx.gsc before the game types that call it.
func managedPaths() []string {
	var ps []string
	for _, m := range StockMaps {
		ps = append(ps, "maps/mp/"+m.ID+".gsc")
	}
	ps = append(ps, fxScriptPath)
	for _, g := range fxGametypes {
		ps = append(ps, "maps/mp/gametypes/"+g+".gsc")
	}
	return ps
}

// syncScripts makes homeMain match the settings. Writes go in install
// order, removals in reverse, so the server never sees a hook whose target
// is missing.
func syncScripts(gameDir, homeMain string, s *Settings) error {
	want, errs := desiredScripts(gameDir, s)
	paths := managedPaths()
	if _, ok := want[fxScriptPath]; ok {
		cur, err := os.ReadFile(filepath.Join(homeMain, filepath.FromSlash(fxScriptPath)))
		if err == nil && !bytes.HasPrefix(cur, []byte(overrideMarker)) {
			// Can't own the target script, so don't hook anything to it.
			errs = append(errs, fmt.Errorf("%s elle değiştirilmiş; vuruş efektleri kurulmadı", fxScriptPath))
			delete(want, fxScriptPath)
			for _, g := range fxGametypes {
				delete(want, "maps/mp/gametypes/"+g+".gsc")
			}
		}
	}
	for i := len(paths) - 1; i >= 0; i-- {
		p := filepath.Join(homeMain, filepath.FromSlash(paths[i]))
		if _, ok := want[paths[i]]; ok {
			continue
		}
		cur, err := os.ReadFile(p)
		if err == nil && bytes.HasPrefix(cur, []byte(overrideMarker)) {
			if err := os.Remove(p); err != nil {
				errs = append(errs, err)
			}
		}
	}
	for _, rel := range paths {
		out, ok := want[rel]
		if !ok {
			continue
		}
		p := filepath.Join(homeMain, filepath.FromSlash(rel))
		cur, err := os.ReadFile(p)
		if err == nil && !bytes.HasPrefix(cur, []byte(overrideMarker)) {
			errs = append(errs, fmt.Errorf("%s elle değiştirilmiş, panel üzerine yazmıyor", rel))
			continue
		}
		if bytes.Equal(cur, out) {
			continue
		}
		if err := writeAtomic(p, out, 0o644); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
