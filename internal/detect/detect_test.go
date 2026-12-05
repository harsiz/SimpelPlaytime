package detect

import (
	"testing"

	"github.com/harsiz/SimpelPlaytime/internal/launchers"
	"github.com/harsiz/SimpelPlaytime/internal/model"
	"github.com/harsiz/SimpelPlaytime/internal/procs"
	"github.com/harsiz/SimpelPlaytime/internal/settings"
)

type fakeLaunchers map[string]launchers.Game

func (f fakeLaunchers) Lookup(p string) (launchers.Game, bool) {
	g, ok := f[p]
	return g, ok
}

func newDetector(mode string, entries []model.Entry, lx LauncherIndex) *Detector {
	st := settings.Defaults()
	st.TrackMode = mode
	st.Ignored = []string{"Annoying.exe"}
	return New(Options{
		Launchers:  lx,
		Settings:   func() settings.Settings { return st },
		Entries:    func() []model.Entry { return entries },
		SystemDirs: []string{`c:\windows\`},
		SelfPID:    42,
		ExeInfo: func(p string) (string, string) {
			switch p {
			case `C:\Program Files\Adobe\Photoshop 2025\Photoshop.exe`:
				return "Adobe Photoshop", "Adobe Photoshop 2025"
			case `C:\Tools\weird.exe`:
				return "Weird Tool Pro", ""
			case `D:\SteamLibrary\steamapps\common\Some Game\Binaries\SomeGame-Win64-Shipping.exe`:
				return "UnrealGame", "UnrealGame"
			}
			return "", ""
		},
	})
}

func TestDatabaseGame(t *testing.T) {
	d := newDetector(settings.TrackWindowed, nil, nil)
	id, ok := d.Identify(procs.Process{PID: 1, Name: "Hades2.exe", Path: `D:\Games\Hades II\Hades2.exe`})
	if !ok || id.Key != "db:hades-ii" || id.Kind != model.KindGame || id.SteamAppID != 1145350 || id.Source != model.SourceDatabase {
		t.Fatalf("got %+v %v", id, ok)
	}
	// games are tracked even without a window and even in games only mode
	d = newDetector(settings.TrackGames, nil, nil)
	if _, ok := d.Identify(procs.Process{PID: 1, Name: "cs2.exe"}); !ok {
		t.Error("games mode should still track games")
	}
}

func TestDatabaseAppNeedsWindow(t *testing.T) {
	d := newDetector(settings.TrackWindowed, nil, nil)
	if _, ok := d.Identify(procs.Process{PID: 1, Name: "Discord.exe", HasWindow: false}); ok {
		t.Error("Discord in the tray (no window) should not count")
	}
	id, ok := d.Identify(procs.Process{PID: 1, Name: "Discord.exe", HasWindow: true})
	if !ok || id.Key != "db:discord" || id.Kind != model.KindApp {
		t.Errorf("got %+v %v", id, ok)
	}
	d = newDetector(settings.TrackGames, nil, nil)
	if _, ok := d.Identify(procs.Process{PID: 1, Name: "Discord.exe", HasWindow: true}); ok {
		t.Error("games mode should skip apps")
	}
}

func TestIgnoredAndSelf(t *testing.T) {
	d := newDetector(settings.TrackAll, nil, nil)
	for _, p := range []procs.Process{
		{PID: 42, Name: "whatever.exe", HasWindow: true},
		{PID: 1, Name: "explorer.exe", HasWindow: true},
		{PID: 1, Name: "annoying.exe", HasWindow: true},
		{PID: 1, Name: "notepad.exe", Path: `C:\Windows\System32\notepad.exe`, HasWindow: true},
		{PID: 1, Name: "", Path: ""},
	} {
		if id, ok := d.Identify(p); ok {
			t.Errorf("%+v should be ignored, got %+v", p, id)
		}
	}
}

func TestCustomRulesWin(t *testing.T) {
	entries := []model.Entry{
		{Key: "custom:my-osu", Name: "My osu", Kind: model.KindGame, Matchers: []model.Matcher{{Type: model.MatchExe, Value: "osu!.exe"}}},
		{Key: "custom:folder", Kind: model.KindGame, Matchers: []model.Matcher{{Type: model.MatchFolder, Value: `E:\Emus\`}}},
		{Key: "custom:exact", Kind: model.KindGame, Matchers: []model.Matcher{{Type: model.MatchPath, Value: `E:\Emus\special.exe`}}},
		{Key: "custom:title", Kind: model.KindGame, Matchers: []model.Matcher{{Type: model.MatchExe, Value: "javaw.exe", Title: "^Modpack"}}},
	}
	d := newDetector(settings.TrackWindowed, entries, nil)
	cases := map[string]procs.Process{
		"custom:my-osu": {PID: 1, Name: "osu!.exe"},
		"custom:folder": {PID: 1, Name: "x.exe", Path: `e:\emus\sub\x.exe`},
		"custom:exact":  {PID: 1, Name: "special.exe", Path: `E:\Emus\special.exe`},
		"custom:title":  {PID: 1, Name: "javaw.exe", Title: "Modpack Cool 1.2"},
		"db:minecraft":  {PID: 1, Name: "javaw.exe", Title: "Minecraft 1.21"},
	}
	for want, p := range cases {
		id, ok := d.Identify(p)
		if !ok || id.Key != want {
			t.Errorf("Identify(%+v) = %+v %v, want %s", p, id, ok, want)
		}
	}
	// the title is part of the cache key for title sensitive exes
	if id, _ := d.Identify(procs.Process{PID: 1, Name: "javaw.exe", Title: "Modpack Cool 1.2"}); id.Key != "custom:title" {
		t.Errorf("cached title lookup = %+v", id)
	}
}

func TestLauncherGames(t *testing.T) {
	lx := fakeLaunchers{
		`D:\SteamLibrary\steamapps\common\Tiny\tiny.exe`:   {Store: "steam", ID: "999", SteamAppID: 999, Name: "Tiny Indie"},
		`D:\SteamLibrary\steamapps\common\Hades\Hades.exe`: {Store: "steam", ID: "1145360", SteamAppID: 1145360, Name: "Hades"},
		`C:\Epic\Cool\Cool.exe`:                            {Store: "epic", ID: "CoolApp", Name: "Cool Game"},
	}
	d := newDetector(settings.TrackWindowed, nil, lx)
	id, ok := d.Identify(procs.Process{PID: 1, Name: "tiny.exe", Path: `D:\SteamLibrary\steamapps\common\Tiny\tiny.exe`})
	if !ok || id.Key != "steam:999" || id.Name != "Tiny Indie" || id.SteamAppID != 999 || id.Source != model.SourceSteam {
		t.Errorf("steam game = %+v %v", id, ok)
	}
	id, ok = d.Identify(procs.Process{PID: 1, Name: "Cool.exe", Path: `C:\Epic\Cool\Cool.exe`})
	if !ok || id.Key != "epic:coolapp" || id.Kind != model.KindGame {
		t.Errorf("epic game = %+v %v", id, ok)
	}
	// helper exes inside a launcher folder are skipped
	lx[`D:\SteamLibrary\steamapps\common\Tiny\UnityCrashHandler64.exe`] = launchers.Game{Store: "steam", SteamAppID: 999}
	if _, ok := d.Identify(procs.Process{PID: 1, Name: "UnityCrashHandler64.exe", Path: `D:\SteamLibrary\steamapps\common\Tiny\UnityCrashHandler64.exe`}); ok {
		t.Error("crash handler should be ignored")
	}
}

func TestHeuristicGameFolder(t *testing.T) {
	d := newDetector(settings.TrackGames, nil, nil)
	p := procs.Process{PID: 1, Name: "SomeGame-Win64-Shipping.exe", Path: `D:\SteamLibrary\steamapps\common\Some Game\Binaries\SomeGame-Win64-Shipping.exe`}
	id, ok := d.Identify(p)
	if !ok || id.Key != "game:some-game" || id.Name != "Some Game" || id.Kind != model.KindGame {
		t.Errorf("heuristic = %+v %v", id, ok)
	}
	p = procs.Process{PID: 1, Name: "vc_redist.x64.exe", Path: `D:\SteamLibrary\steamapps\common\Some Game\_CommonRedist\vc_redist.x64.exe`}
	if _, ok := d.Identify(p); ok {
		t.Error("redist installer should be ignored")
	}
}

func TestAutoApps(t *testing.T) {
	d := newDetector(settings.TrackWindowed, nil, nil)
	id, ok := d.Identify(procs.Process{PID: 1, Name: "weird.exe", Path: `C:\Tools\weird.exe`, HasWindow: true})
	if !ok || id.Key != "exe:weird.exe" || id.Name != "Weird Tool Pro" || id.Kind != model.KindApp || id.Source != model.SourceAuto {
		t.Errorf("auto app = %+v %v", id, ok)
	}
	if _, ok := d.Identify(procs.Process{PID: 1, Name: "background.exe", Path: `C:\Tools\background.exe`}); ok {
		t.Error("windowless app should not count in windowed mode")
	}
	d = newDetector(settings.TrackAll, nil, nil)
	if id, ok := d.Identify(procs.Process{PID: 1, Name: "background.exe", Path: `C:\Tools\background.exe`}); !ok || id.Name != "Background" {
		t.Errorf("all mode should track everything: %+v %v", id, ok)
	}
	// db apps get their nice name
	d = newDetector(settings.TrackWindowed, nil, nil)
	id, _ = d.Identify(procs.Process{PID: 1, Name: "Photoshop.exe", Path: `C:\Program Files\Adobe\Photoshop 2025\Photoshop.exe`, HasWindow: true})
	if id.Name != "Adobe Photoshop" || id.Key != "db:adobe-photoshop" {
		t.Errorf("photoshop = %+v", id)
	}
}

func TestAppKey(t *testing.T) {
	cases := []struct{ name, path, want string }{
		{"code.exe", `c:\users\me\appdata\local\programs\microsoft vs code\code.exe`, "code.exe"},
		{"launcher.exe", `c:\games\cool thing\launcher.exe`, "launcher.exe@cool thing"},
		{"java.exe", `c:\program files\temurin\bin\java.exe`, "java.exe@temurin"},
		{"launcher.exe", "", "launcher.exe"},
	}
	for _, c := range cases {
		if got := AppKey(c.name, c.path); got != c.want {
			t.Errorf("AppKey(%q, %q) = %q, want %q", c.name, c.path, got, c.want)
		}
	}
}

func TestGameFolder(t *testing.T) {
	cases := []struct {
		path, want string
		ok         bool
	}{
		{`D:\SteamLibrary\steamapps\common\Hades II\Hades2.exe`, "Hades II", true},
		{`C:\Program Files\Epic Games\Fortnite\FortniteGame\Binaries\Win64\x.exe`, "Fortnite", true},
		{`C:\Program Files (x86)\Epic Games\Launcher\Portal\Binaries\Win64\EpicGamesLauncher.exe`, "", false},
		{`D:\Games\Celeste\Celeste.exe`, "Celeste", true},
		{`C:\Users\me\Games\Thing\thing.exe`, "Thing", true},
		{`C:\Program Files\Some\games\x\x.exe`, "", false},
		{`/home/me/.steam/steam/steamapps/common/Terraria/Terraria.bin.x86_64`, "Terraria", true},
		{`D:\SteamLibrary\steamapps\common\loose.exe`, "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := GameFolder(c.path)
		if got != c.want || ok != c.ok {
			t.Errorf("GameFolder(%q) = %q %v, want %q %v", c.path, got, ok, c.want, c.ok)
		}
	}
}

func TestPrettyExeName(t *testing.T) {
	if got := PrettyExeName("my_cool-app.exe"); got != "My cool app" {
		t.Errorf("got %q", got)
	}
}

func TestInvalidateRebuildsCustom(t *testing.T) {
	var entries []model.Entry
	d := newDetector(settings.TrackWindowed, nil, nil)
	d.opts.Entries = func() []model.Entry { return entries }
	p := procs.Process{PID: 1, Name: "thing.exe", Path: `C:\X\thing.exe`, HasWindow: true}
	if id, _ := d.Identify(p); id.Key != "exe:thing.exe" {
		t.Fatalf("before = %+v", id)
	}
	entries = []model.Entry{{Key: "custom:thing", Kind: model.KindGame, Matchers: []model.Matcher{{Type: model.MatchExe, Value: "THING.exe"}}}}
	d.Invalidate()
	if id, _ := d.Identify(p); id.Key != "custom:thing" {
		t.Errorf("after invalidate = %+v", id)
	}
}

func gfnProc(exe string, titles ...string) procs.Process {
	p := procs.Process{PID: 7, Name: exe, Path: `C:\Users\me\AppData\Local\NVIDIA Corporation\GeForceNOW\CEF\` + exe, HasWindow: true, Titles: titles}
	if len(titles) > 0 {
		p.Title = titles[0]
	}
	return p
}

func TestGeForceNowGames(t *testing.T) {
	entries := []model.Entry{
		{Key: "steam:999", Name: "Tiny Indie", Kind: model.KindGame},
		{Key: "custom:apex", Name: "Apex Legends", Kind: model.KindGame},
	}
	d := newDetector(settings.TrackWindowed, entries, nil)
	cases := []struct {
		p        procs.Process
		key      string
		name     string
		source   model.Source
		steamApp int
	}{
		// the real game, from the database, by name
		{gfnProc("GeForceNOW.exe", "GeForce NOW", "Fortnite\u00ae on GeForce NOW"), "db:fortnite", "Fortnite", model.SourceDatabase, 0},
		{gfnProc("GeForceNOW.exe", "Wuthering Waves bei GeForce NOW"), "db:wuthering-waves", "Wuthering Waves", model.SourceDatabase, 0},
		// aliases and editions
		{gfnProc("GeForceNOW.exe", "Grand Theft Auto V Enhanced on GeForce NOW"), "db:grand-theft-auto-v", "Grand Theft Auto V", model.SourceDatabase, 271590},
		{gfnProc("GeForceNOW.exe", "Cyberpunk 2077: Ultimate Edition on GeForce NOW"), "db:cyberpunk-2077", "Cyberpunk 2077", model.SourceDatabase, 1091500},
		{gfnProc("GeForceNOW.exe", "Call of Duty\u00ae: Black Ops 6 on GeForce NOW"), "db:call-of-duty", "Call of Duty", model.SourceDatabase, 1938090},
		// entries already in the library win (even custom ones)
		{gfnProc("GeForceNOW.exe", "Tiny Indie on GeForce NOW"), "steam:999", "Tiny Indie", model.SourceGFN, 0},
		{gfnProc("GeForceNOW.exe", "Apex Legends\u2122 on GeForce NOW"), "custom:apex", "Apex Legends", model.SourceGFN, 0},
		// never seen before: a new game entry
		{gfnProc("GeForceNOW.exe", "Brand New Game Deluxe Edition on GeForce NOW"), "gfn:brand-new-game", "Brand New Game", model.SourceGFN, 0},
		// the streamer process with a bare title
		{gfnProc("GeForceNOWStreamer.exe", "Valorant"), "db:valorant", "Valorant", model.SourceDatabase, 0},
	}
	for _, c := range cases {
		id, ok := d.Identify(c.p)
		if !ok || id.Key != c.key || id.Kind != model.KindGame || id.Via != model.ViaGeForceNow || id.Source != c.source || id.SteamAppID != c.steamApp {
			t.Errorf("Identify(%v) = %+v %v, want key %s", c.p.Titles, id, ok, c.key)
			continue
		}
		if id.Source != model.SourceGFN && id.Name != c.name {
			t.Errorf("name = %q, want %q", id.Name, c.name)
		}
		if c.source == model.SourceGFN && c.key == "gfn:brand-new-game" && id.Name != c.name {
			t.Errorf("new game name = %q", id.Name)
		}
	}
}

func TestGeForceNowLauncherAndToggle(t *testing.T) {
	d := newDetector(settings.TrackWindowed, nil, nil)
	// just browsing the library: the app itself, as an app
	id, ok := d.Identify(gfnProc("GeForceNOW.exe", "GeForce NOW"))
	if !ok || id.Key != "db:geforce-now" || id.Kind != model.KindApp || id.Via != "" {
		t.Errorf("launcher = %+v %v", id, ok)
	}
	// the same process once a game starts (titles change, the cache must not stick)
	id, _ = d.Identify(gfnProc("GeForceNOW.exe", "GeForce NOW", "Fortnite on GeForce NOW"))
	if id.Key != "db:fortnite" {
		t.Errorf("after the game started = %+v", id)
	}
	// the streamer without a game is nothing
	if id, ok := d.Identify(gfnProc("GeForceNOWStreamer.exe", "GeForce NOW Streamer")); ok {
		t.Errorf("idle streamer = %+v", id)
	}
	// games only mode: the launcher is not a game
	if _, ok := newDetector(settings.TrackGames, nil, nil).Identify(gfnProc("GeForceNOW.exe", "GeForce NOW")); ok {
		t.Error("launcher should not count in games only mode")
	}

	// switched off: GeForce NOW is just an app again
	st := settings.Defaults()
	st.TrackGeForceNow = false
	off := New(Options{Settings: func() settings.Settings { return st }, SystemDirs: []string{`c:\windows\`}})
	id, ok = off.Identify(gfnProc("GeForceNOW.exe", "GeForce NOW", "Fortnite on GeForce NOW"))
	if !ok || id.Key != "db:geforce-now" || id.Via != "" {
		t.Errorf("disabled = %+v %v", id, ok)
	}
}

func TestNativeLaunchJoinsCloudEntry(t *testing.T) {
	entries := []model.Entry{{Key: "gfn:tiny-indie", Name: "Tiny Indie", Kind: model.KindGame, Source: model.SourceGFN}}
	lx := fakeLaunchers{`D:\SteamLibrary\steamapps\common\Tiny\tiny.exe`: {Store: "steam", ID: "999", SteamAppID: 999, Name: "Tiny Indie"}}
	d := newDetector(settings.TrackWindowed, entries, lx)
	id, ok := d.Identify(procs.Process{PID: 1, Name: "tiny.exe", Path: `D:\SteamLibrary\steamapps\common\Tiny\tiny.exe`})
	if !ok || id.Key != "gfn:tiny-indie" || id.Via != "" {
		t.Errorf("native after cloud = %+v %v", id, ok)
	}
}
