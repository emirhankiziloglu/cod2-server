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
	// headshots-only fun mode: may drop the damage before stock handles it
	{regexp.MustCompile(`(?m)^Callback_PlayerDamage\(eInflictor, eAttacker, iDamage, iDFlags, sMeansOfDeath, sWeapon, vPoint, vDir, sHitLoc, psOffsetTime\)(\r?\n)\{`),
		`Callback_PlayerDamage(eInflictor, eAttacker, iDamage, iDFlags, sMeansOfDeath, sWeapon, vPoint, vDir, sHitLoc, psOffsetTime)${1}{ if(self maps\mp\gametypes\_panel_fx::blockDamage(eAttacker, sMeansOfDeath, sHitLoc)) return;`},
	{regexp.MustCompile(`(?m)^endMap\(\)(\r?\n)\{`),
		`endMap()${1}{ level thread maps\mp\gametypes\_panel_fx::onMatchEnd();`},
}

// CTF flag events for callouts and capture / return stats.
func patchCTF(b []byte) ([]byte, error) {
	var err error
	for _, r := range [][2]string{
		{`other.score += 10;`, `other.score += 10; level thread maps\mp\gametypes\_panel_fx::onFlag("capture", other);`},
		{`other.score += 2;`, `other.score += 2; level thread maps\mp\gametypes\_panel_fx::onFlag("return", other);`},
		{`other pickupFlag(self);`, `other pickupFlag(self); level thread maps\mp\gametypes\_panel_fx::onFlag("take", other);`},
	} {
		if b, err = replaceOnce(b, r[0], r[1]); err != nil {
			return nil, err
		}
	}
	return b, nil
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

// Axis look hooks: every `+ game["axis"]` that builds an asset name (CTF
// flags, HQ radio icon, grenades, weapon menu) asks _panel_fx instead,
// which returns "german" unless the map chose another Axis nation.
const axisLookCall = `maps\mp\gametypes\_panel_fx::axisLook()`

func patchAxisConcat(src []byte, want int) ([]byte, error) {
	old := []byte(`+ game["axis"]`)
	if n := bytes.Count(src, old); want >= 0 && n != want {
		return nil, fmt.Errorf("mihver satırı %d kez bulundu (beklenen %d)", n, want)
	}
	return bytes.ReplaceAll(src, old, []byte(`+ `+axisLookCall)), nil
}

func replaceOnce(src []byte, old, new string) ([]byte, error) {
	if n := bytes.Count(src, []byte(old)); n != 1 {
		return nil, fmt.Errorf("satır %d kez bulundu: %s", n, old)
	}
	return bytes.Replace(src, []byte(old), []byte(new), 1), nil
}

var geVoiceRe = regexp.MustCompile(`"GE_(mp_[A-Za-z0-9_]+)"`)

// Stock helper scripts patched for the Axis look, keyed by path.
var helperPatches = []struct {
	path  string
	patch func([]byte) ([]byte, error)
}{
	{"maps/mp/gametypes/_menus.gsc", func(b []byte) ([]byte, error) {
		// Only the weapon menu: the team menu name must stay "team_<allies>german".
		return replaceOnce(b, `game["menu_weapon_axis"] = "weapon_" + game["axis"];`,
			`game["menu_weapon_axis"] = "weapon_" + `+axisLookCall+`;`)
	}},
	{"maps/mp/gametypes/_weapons.gsc", func(b []byte) ([]byte, error) {
		var err error
		if b, err = replaceOnce(b, `pistoltype = "luger_mp";`, `pistoltype = maps\mp\gametypes\_panel_fx::axisPistol();`); err != nil {
			return nil, err
		}
		if b, err = replaceOnce(b, `grenadetype = "frag_grenade_german_mp";`, `grenadetype = "frag_grenade_" + `+axisLookCall+` + "_mp";`); err != nil {
			return nil, err
		}
		if b, err = replaceOnce(b, `smokegrenadetype = "smoke_grenade_german_mp";`, `smokegrenadetype = "smoke_grenade_" + `+axisLookCall+` + "_mp";`); err != nil {
			return nil, err
		}
		return patchAxisConcat(b, 2)
	}},
	{"maps/mp/gametypes/_quickmessages.gsc", func(b []byte) ([]byte, error) {
		if n := len(geVoiceRe.FindAllIndex(b, -1)); n < 20 {
			return nil, fmt.Errorf("Alman ses satırı %d kez bulundu", n)
		}
		return geVoiceRe.ReplaceAll(b, []byte(`maps\mp\gametypes\_panel_fx::axisVoice() + "_${1}"`)), nil
	}},
}

// desiredScripts returns the overlay files the settings call for, keyed by
// path relative to fs_homepath/main.
func desiredScripts(gameDir string, s *Settings) (map[string][]byte, []error) {
	want := map[string][]byte{}
	var errs []error
	for _, m := range StockMaps {
		allies, axis, patched := s.teamsFor(m)
		if !patched {
			continue
		}
		p := "maps/mp/" + m.ID + ".gsc"
		src, err := readStockScript(gameDir, p)
		if err == nil {
			src, err = patchMapTeams(src, allies, axis)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s takımları: %w", m.ID, err))
			continue
		}
		want[p] = withMarker("allies="+allies+" axis="+axis, src)
	}
	if s.FxHits || s.FxAnnounce || s.FxAwards || s.FxStats || s.FunMode != "" || s.QuietAmbient || s.HiFiSound || s.Sprint || s.needsTeamLooks() {
		fx := map[string][]byte{fxScriptPath: withMarker("hit feedback", panelFxScript)}
		var fxErr error
		for _, g := range fxGametypes {
			p := "maps/mp/gametypes/" + g + ".gsc"
			src, err := readStockScript(gameDir, p)
			if err == nil {
				src, err = patchGametype(src)
			}
			if err == nil {
				src, err = patchAxisConcat(src, -1)
			}
			if err == nil && g == "ctf" {
				src, err = patchCTF(src)
			}
			if err != nil {
				fxErr = fmt.Errorf("vuruş efektleri (%s): %w", g, err)
				break
			}
			fx[p] = withMarker("hit feedback hooks", src)
		}
		for _, h := range helperPatches {
			if fxErr != nil {
				break
			}
			src, err := readStockScript(gameDir, h.path)
			if err == nil {
				src, err = h.patch(src)
			}
			if err != nil {
				fxErr = fmt.Errorf("takım görünümü (%s): %w", h.path, err)
				break
			}
			fx[h.path] = withMarker("team look hooks", src)
		}
		// All or nothing: a hooked script without its target would stop
		// the map from loading.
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
// _panel_fx.gsc before the scripts that call it.
func managedPaths() []string {
	var ps []string
	for _, m := range StockMaps {
		ps = append(ps, "maps/mp/"+m.ID+".gsc")
	}
	ps = append(ps, fxScriptPath)
	for _, h := range helperPatches {
		ps = append(ps, h.path)
	}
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
			for _, h := range helperPatches {
				delete(want, h.path)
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
