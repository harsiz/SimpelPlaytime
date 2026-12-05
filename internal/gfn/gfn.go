// Package gfn understands the GeForce NOW PC app. While a game streams, the
// app's window is titled like "Fortnite on GeForce NOW" (the connector word
// depends on the app language: "bei", "en", "sur", ...). That title is all
// we need to count the cloud session towards the real game.
package gfn

import (
	"strings"
	"unicode"

	"github.com/harsiz/SimpelPlaytime/internal/gamedb"
)

// Exe names of the GeForce NOW PC app (lower case).
const (
	AppExe      = "geforcenow.exe"
	StreamerExe = "geforcenowstreamer.exe"
)

// IsExe reports whether a lower case exe name belongs to GeForce NOW.
func IsExe(lname string) bool { return lname == AppExe || lname == StreamerExe }

// IsStreamer reports whether the exe is the streaming helper process.
func IsStreamer(lname string) bool { return lname == StreamerExe }

// titles that never mean a game is running (compared lower case)
var ignored = map[string]bool{
	"": true, "geforce now": true, "nvidia geforce now": true, "geforcenow": true,
	"geforce-now": true, "geforce now streamer": true, "nvidia": true, "settings": true,
	"overlay": true, "main": true, "cefwindow": true, "crashexit": true, "system": true,
	"games": true, "library": true, "home": true, "nvidia corporation": true,
	"geforce now - games": true, "loading": true, "queue": true,
}

// words that glue the game name to "GeForce NOW" in the app's languages
var connectors = map[string]bool{
	"on": true, "en": true, "in": true, "bei": true, "auf": true, "sur": true, "su": true,
	"no": true, "na": true, "em": true, "op": true, "w": true, "på": true, "i": true,
	"via": true, "at": true, "à": true, "sobre": true, "über": true, "на": true, "в": true,
	"di": true, "z": true, "with": true, "-": true,
}

// clean drops trademark symbols and squashes whitespace.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		switch r {
		case '™', '®', '©', '℠':
			return -1
		case '–', '—', '‒':
			return '-'
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func trimSeparators(s string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(s), "-|:·•"))
}

// GameFromTitle pulls the game name out of a GeForce NOW window title.
// bare allows titles without "GeForce NOW" in them (the streamer process
// may title its window with just the game name).
func GameFromTitle(title string, bare bool) (string, bool) {
	t := clean(title)
	l := strings.ToLower(t)
	if ignored[l] {
		return "", false
	}
	const brand = "geforce now"
	i := strings.Index(l, brand)
	if i < 0 {
		if !bare || len(t) < 2 {
			return "", false
		}
		return t, true
	}
	before := strings.TrimSpace(t[:i])
	after := strings.TrimSpace(t[i+len(brand):])
	var game string
	switch {
	case before != "":
		// "Fortnite on GeForce NOW", "Fortnite - GeForce NOW"
		words := strings.Fields(trimSeparators(before))
		for len(words) > 0 && connectors[strings.ToLower(words[len(words)-1])] {
			words = words[:len(words)-1]
		}
		game = trimSeparators(strings.Join(words, " "))
		if strings.EqualFold(game, "nvidia") {
			game = trimSeparators(after)
		}
	default:
		// "GeForce NOW - Fortnite"
		game = trimSeparators(after)
	}
	if ignored[strings.ToLower(game)] || len([]rune(game)) < 2 {
		return "", false
	}
	return game, true
}

// GameFromTitles returns the first game found in a list of window titles.
func GameFromTitles(titles []string, bare bool) (string, bool) {
	for _, t := range titles {
		if g, ok := GameFromTitle(t, bare); ok {
			return g, true
		}
	}
	return "", false
}

var storeTags = []string{
	"steam", "epic games store", "epic games", "epic", "xbox", "pc game pass", "game pass",
	"microsoft store", "ubisoft connect", "ubisoft+", "battle.net", "ea app", "gog", "gog.com",
}

// editionWords may stand before "Edition" in names like "Cyberpunk 2077
// Ultimate Edition" or "Sea of Thieves 2025 Edition".
var editionWords = map[string]bool{
	"deluxe": true, "ultimate": true, "gold": true, "standard": true, "complete": true,
	"definitive": true, "goty": true, "legendary": true, "anniversary": true, "special": true, "enhanced": true, "premium": true, "digital": true,
	"collector's": true, "collectors": true, "extended": true, "platinum": true, "royal": true,
	"standard+": true, "launch": true, "founder's": true, "founders": true, "season": true,
}

// variant strips store tags and edition suffixes ("Grand Theft Auto V
// Enhanced (Steam)" -> "Grand Theft Auto V").
func variant(name string) string {
	s := clean(name)
	for {
		changed := false
		ts := strings.TrimSpace(s)
		// trailing "(Steam)" / "[Epic Games Store]"
		if strings.HasSuffix(ts, ")") || strings.HasSuffix(ts, "]") {
			open := "("
			if strings.HasSuffix(ts, "]") {
				open = "["
			}
			if i := strings.LastIndex(ts, open); i > 0 {
				s, changed = ts[:i], true
				continue
			}
		}
		l := strings.ToLower(ts)
		for _, tag := range storeTags {
			for _, sep := range []string{" - ", ": ", " | "} {
				if strings.HasSuffix(l, sep+tag) && len(l) > len(sep+tag) {
					s, changed = ts[:len(ts)-len(sep+tag)], true
					break
				}
			}
			if changed {
				break
			}
		}
		if changed {
			continue
		}
		words := strings.Fields(trimSeparators(ts))
		n := len(words)
		if n > 1 {
			last := strings.ToLower(words[n-1])
			switch {
			case last == "edition":
				k := n - 1
				for steps := 0; k > 1 && steps < 4; steps++ {
					if k > 4 && strings.EqualFold(strings.Join(words[k-4:k], " "), "game of the year") {
						k -= 4
						continue
					}
					w := strings.ToLower(words[k-1])
					if editionWords[w] || isYear(w) {
						k--
						continue
					}
					break
				}
				words, changed = words[:k], true
			case last == "enhanced" || last == "legacy" || last == "goty":
				words, changed = words[:n-1], true
			case last == "cut" && n > 2 && strings.HasPrefix(strings.ToLower(words[n-2]), "director"):
				words, changed = words[:n-2], true
			}
		}
		if !changed {
			return trimSeparators(strings.Join(words, " "))
		}
		s = strings.Join(words, " ")
	}
}

func isYear(w string) bool {
	if len(w) != 4 {
		return false
	}
	for _, r := range w {
		if r < '0' || r > '9' {
			return false
		}
	}
	return w >= "1990" && w <= "2099"
}

// Keys returns the normalized names to look a GeForce NOW game up by, best
// match first: the name as shown, then without store tags and editions.
func Keys(name string) []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range []string{name, variant(name)} {
		k := gamedb.NormalizeName(n)
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

// DisplayName is the name used for a game that only exists on GeForce NOW
// (store tags removed, edition kept off).
func DisplayName(name string) string {
	if v := variant(name); v != "" {
		return v
	}
	return clean(name)
}
