package gfn

import (
	"reflect"
	"testing"
)

func TestGameFromTitle(t *testing.T) {
	cases := []struct {
		title string
		bare  bool
		want  string
		ok    bool
	}{
		{"Fortnite on GeForce NOW", false, "Fortnite", true},
		{"Fortnite® on GeForce NOW", false, "Fortnite", true},
		{"Wuthering Waves bei GeForce NOW", false, "Wuthering Waves", true},
		{"Forza Horizon 6 en GeForce NOW", false, "Forza Horizon 6", true},
		{"Cyberpunk 2077 sur GeForce NOW", false, "Cyberpunk 2077", true},
		{"Tom Clancy's Rainbow Six® Siege on GeForce NOW", false, "Tom Clancy's Rainbow Six Siege", true},
		{"Counter-Strike 2 - GeForce NOW", false, "Counter-Strike 2", true},
		{"Halo 3 – GeForce NOW", false, "Halo 3", true},
		{"GeForce NOW - Destiny 2", false, "Destiny 2", true},
		{"GEFORCE NOW: Marvel Rivals", false, "Marvel Rivals", true},
		{"  Hades II   on   GeForce NOW  ", false, "Hades II", true},
		{"GeForce NOW", false, "", false},
		{"NVIDIA GeForce NOW", false, "", false},
		{"Settings", false, "", false},
		{"Settings", true, "", false},
		{"CEFWindow", true, "", false},
		{"", true, "", false},
		{"Fortnite", false, "", false},
		{"Fortnite", true, "Fortnite", true},
		{"on GeForce NOW", false, "", false},
	}
	for _, c := range cases {
		got, ok := GameFromTitle(c.title, c.bare)
		if got != c.want || ok != c.ok {
			t.Errorf("GameFromTitle(%q, %v) = %q %v, want %q %v", c.title, c.bare, got, ok, c.want, c.ok)
		}
	}
}

func TestGameFromTitles(t *testing.T) {
	g, ok := GameFromTitles([]string{"GeForce NOW", "Settings", "Valorant on GeForce NOW"}, false)
	if !ok || g != "Valorant" {
		t.Errorf("got %q %v", g, ok)
	}
	if _, ok := GameFromTitles([]string{"GeForce NOW"}, false); ok {
		t.Error("the launcher alone is not a game")
	}
	if _, ok := GameFromTitles(nil, true); ok {
		t.Error("no titles is no game")
	}
}

func TestExeNames(t *testing.T) {
	if !IsExe("geforcenow.exe") || !IsExe("geforcenowstreamer.exe") || IsExe("geforce.exe") {
		t.Error("IsExe")
	}
	if !IsStreamer("geforcenowstreamer.exe") || IsStreamer("geforcenow.exe") {
		t.Error("IsStreamer")
	}
}

func TestKeysAndVariants(t *testing.T) {
	cases := map[string][]string{
		"Fortnite":                                          {"fortnite"},
		"Grand Theft Auto V Enhanced":                       {"grandtheftautovenhanced", "grandtheftautov"},
		"Cyberpunk 2077: Ultimate Edition":                  {"cyberpunk2077ultimateedition", "cyberpunk2077"},
		"The Witcher 3: Wild Hunt Game of the Year Edition": {"thewitcher3wildhuntgameoftheyearedition", "thewitcher3wildhunt"},
		"Sea of Thieves 2025 Edition":                       {"seaofthieves2025edition", "seaofthieves"},
		"Baldur's Gate 3 (Steam)":                           {"baldursgate3steam", "baldursgate3"},
		"Death Stranding Director's Cut":                    {"deathstrandingdirectorscut", "deathstranding"},
		"Satisfactory - Epic Games Store":                   {"satisfactoryepicgamesstore", "satisfactory"},
		"Mass Effect Legendary Edition":                     {"masseffectlegendaryedition", "masseffect"},
		"Edition":                                           {"edition"},
	}
	for in, want := range cases {
		if got := Keys(in); !reflect.DeepEqual(got, want) {
			t.Errorf("Keys(%q) = %v, want %v", in, got, want)
		}
	}
	if DisplayName("Some Game Deluxe Edition (Steam)") != "Some Game" {
		t.Errorf("DisplayName = %q", DisplayName("Some Game Deluxe Edition (Steam)"))
	}
	if DisplayName("Fortnite™") != "Fortnite" {
		t.Errorf("DisplayName = %q", DisplayName("Fortnite™"))
	}
}
