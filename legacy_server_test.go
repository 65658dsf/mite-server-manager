// Author: NingMeng123
package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLegacyServerRequiresFishModLoaderAndMinecraftJars(t *testing.T) {
	directory := t.TempDir()
	launcher := "1.6.4-MITE-HDS_FMLv3.4.2.jar"
	for _, file := range []string{launcher, "MITE-HDS.jar"} {
		if file == "MITE-HDS.jar" && legacyServerJar(directory) != "" {
			t.Fatal("identified a launcher without its Minecraft server JAR")
		}
		if err := os.WriteFile(filepath.Join(directory, file), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if !isServerDirectory(directory) || legacyServerJar(directory) != launcher {
		t.Fatal("did not recognize the FishModLoader server")
	}
	app := newApp([]string{"--server", directory})
	if got := app.GetRuntime(); got.ServerType != "legacy" || got.JavaMajor != 17 ||
		got.RequiresEULA || got.PackVersion != "" {
		t.Fatalf("unexpected legacy runtime settings: %+v", got)
	}
}

func TestCachedJavaCompatibilityDependsOnServerProfile(t *testing.T) {
	javas := []JavaInstallation{
		{Version: "21.0.10", Architecture: "x64", Compatible: true},
		{Version: "17.0.12", Architecture: "x86"},
		{Version: "17.0.5", Architecture: "64-bit"},
	}
	rankJavaInstallations(javas, legacyJavaMajor)
	if !javas[0].Compatible || javas[0].Version != "17.0.5" || javas[1].Compatible || javas[2].Compatible {
		t.Fatalf("unexpected legacy Java compatibility: %+v", javas)
	}
	rankJavaInstallations(javas, modernJavaMajor)
	if !javas[0].Compatible || javas[0].Version != "21.0.10" || javas[1].Compatible || javas[2].Compatible {
		t.Fatalf("unexpected modern Java compatibility: %+v", javas)
	}
}

func TestLegacyPlayerRosterSpansTwoLogLines(t *testing.T) {
	session := NewSession()
	session.legacy = true
	session.observe(`[00:57:54] [Server thread/INFO]: There are 2/30 players online:`)
	session.observe(`[00:57:54] [Server thread/INFO]: Alice, Bob`)
	if got := session.Snapshot(0).Players; !slices.Equal(got, []string{"Alice", "Bob"}) {
		t.Fatalf("unexpected legacy player list: %v", got)
	}
	session.observe(`[00:57:55] [Server thread/INFO]: There are 0/30 players online:`)
	session.observe(`[00:57:55] [Server thread/INFO]: `)
	if got := session.Snapshot(0).Players; len(got) != 0 {
		t.Fatalf("empty list did not clear player names: %v", got)
	}
}
