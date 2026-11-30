package main

import "sort"

// Stock CoD2 1.3 weapon restrictions. The stock _weapons.gsc reads
// scr_allow_<id> and re-checks it during the match, so a disabled weapon
// leaves the weapon menu at once. The check only runs when a weapon is
// picked from the menu: players who already chose it keep spawning with it
// until they pick another one.

type WeaponInfo struct {
	ID     string `json:"id"` // scr_allow_<id>
	Name   string `json:"name"`
	Class  string `json:"class"`  // tüfek, hafif makineli, ...
	Nation string `json:"nation"` // american, british, russian, german, all
}

var Weapons = []WeaponInfo{
	{"m1carbine", "M1 Carbine", "Tüfek", "american"},
	{"m1garand", "M1 Garand", "Tüfek", "american"},
	{"thompson", "Thompson", "Hafif makineli", "american"},
	{"greasegun", "M3 Grease Gun", "Hafif makineli", "american"},
	{"bar", "BAR", "Ağır makineli", "american"},
	{"springfield", "Springfield (dürbünlü)", "Keskin nişancı", "american"},
	{"enfield", "Lee-Enfield", "Tüfek", "british"},
	{"sten", "Sten", "Hafif makineli", "british"},
	{"bren", "Bren", "Ağır makineli", "british"},
	{"enfieldsniper", "Lee-Enfield (dürbünlü)", "Keskin nişancı", "british"},
	{"nagant", "Mosin-Nagant", "Tüfek", "russian"},
	{"svt40", "SVT-40", "Tüfek", "russian"},
	{"ppsh", "PPSh-41", "Hafif makineli", "russian"},
	{"pps42", "PPS-42", "Hafif makineli", "russian"},
	{"nagantsniper", "Mosin-Nagant (dürbünlü)", "Keskin nişancı", "russian"},
	{"kar98k", "Kar98k", "Tüfek", "german"},
	{"g43", "Gewehr 43", "Tüfek", "german"},
	{"mp40", "MP40", "Hafif makineli", "german"},
	{"mp44", "StG 44", "Ağır makineli", "german"},
	{"kar98ksniper", "Kar98k (dürbünlü)", "Keskin nişancı", "german"},
	{"shotgun", "Pompalı tüfek", "Pompalı", "all"},
	{"fraggrenades", "El bombası", "Bomba", "all"},
	{"smokegrenades", "Sis bombası", "Bomba", "all"},
}

func validWeapon(id string) bool {
	for _, w := range Weapons {
		if w.ID == id {
			return true
		}
	}
	return false
}

// normalizeDisabled keeps known weapon ids, once, in a stable order.
func normalizeDisabled(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, id := range in {
		if validWeapon(id) && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}
