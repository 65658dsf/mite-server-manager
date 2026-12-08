// Author: NingMeng123
package main

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfigTestJar(t *testing.T, dir, name, modID string, resources map[string]string) {
	t.Helper()
	f, err := os.Create(filepath.Join(dir, "mods", name))
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	resources["META-INF/neoforge.mods.toml"] = "[[mods]]\nmodId = \"" + modID + "\"\n"
	for path, text := range resources {
		entry, err := z.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = entry.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestConfigFromInstalledJar(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "mods"), 0755); err != nil {
		t.Fatal(err)
	}
	const source = "modern_ite/gameplay-defaults.toml"
	resources := map[string]string{
		source:                              "[Future]\ncustom = 3\nnew_flag = true\n[Future.Nested]\n\"a.b\" = 1.25\n[Other]\nignored = []\n",
		"modern_ite/config-lang-zh_cn.json": `{"modern_ite.config.new_flag":"旧名","modern_ite.config.new_flag.tooltip":"说明"}`,
		"assets/modern_ite/lang/zh_cn.json": `{"modern_ite.config.new_flag":"新开关","item.other":"ignore"}`,
		"assets/modern_ite/lang/en_us.json": `{"modern_ite.config.new_flag":"New flag"}`,
	}
	writeConfigTestJar(t, dir, "mite-unrelated.jar", "unrelated", map[string]string{source: "wrong = false"})
	writeConfigTestJar(t, dir, "renamed.jar", "modern_ite", resources)
	snapshot, err := readConfig(dir, "ite")
	if err != nil || snapshot.Exists || len(snapshot.Fields) != 4 {
		t.Fatalf("first run: %+v %v", snapshot, err)
	}
	if _, err = os.Stat(filepath.Join(dir, "config")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read created config: %v", err)
	}
	if snapshot.Labels["zh-CN"]["new_flag"] != "新开关" || snapshot.Labels["zh-CN"]["new_flag.tooltip"] != "说明" ||
		snapshot.Labels["en"]["new_flag"] != "New flag" || len(snapshot.Labels["zh-CN"]) != 2 {
		t.Fatal(snapshot.Labels)
	}
	saved, err := saveTOML(dir, "ite", map[string]string{"/Future/custom": "17"}, snapshot.Revision)
	if err != nil || !saved.Exists || strings.TrimSpace(saved.Text) != "Future.custom = 17" {
		t.Fatalf("save: %+v %v", saved, err)
	}
	disk := "# original\r\n[Future] # preserve\r\n\tcustom = 17 # keep\r\n# dynamic option\r\ndynamic = 4\r\n"
	if err = os.WriteFile(saved.Path, []byte(disk), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err = readConfig(dir, "ite")
	if err != nil || len(snapshot.Fields) != 5 {
		t.Fatalf("merged: %+v %v", snapshot, err)
	}
	if snapshot.Fields[0].Value != "17" || snapshot.Fields[0].Bundled || snapshot.Fields[1].Key != "dynamic" {
		t.Fatal(snapshot.Fields)
	}
	saved, err = saveTOML(dir, "ite", map[string]string{"/Future/custom": "18", "/Future/Nested/a.b": "2.5", "/Future/new_flag": "false"}, snapshot.Revision)
	want := strings.Replace(strings.Replace(disk, "custom = 17", "custom = 18", 1), "\tcustom", "new_flag = false\r\nNested.\"a.b\" = 2.5\r\n\tcustom", 1)
	if err != nil || saved.Text != want {
		t.Fatalf("selective save:\n%q\nwant %q\n%v", saved.Text, want, err)
	}
	resources[source] += "from_update = 3\n"
	writeConfigTestJar(t, dir, "renamed.jar", "modern_ite", resources)
	if _, err = saveTOML(dir, "ite", map[string]string{"/Future/custom": "1"}, saved.Revision); !errors.Is(err, errConfigConflict) {
		t.Fatal("stale JAR defaults accepted", err)
	}
	current, err := readConfig(dir, "ite")
	if err != nil || current.Text != want || len(current.Fields) != 6 {
		t.Fatalf("upgrade: %+v %v", current, err)
	}
}

func TestBundledConfigDoesNotReopenInlineOrArrayTables(t *testing.T) {
	disk := "inline = { present = 1 }\n[[rows]]\n[regular]"
	defaults := "[inline]\nnew = false\n[rows]\nnew = false\n[regular]\nnew = true\n"
	layout, err := parseTOMLForm(defaults)
	if err != nil {
		t.Fatal(err)
	}
	mod := modConfigResources{entries: layout.fields}
	fields, err := readTOMLFields(disk, mod)
	if err != nil || len(fields) != 2 || fields[1].ID != "/regular/new" {
		t.Fatalf("conflict: %+v %v", fields, err)
	}
	saved, err := applyTOMLFields(disk, map[string]string{"/regular/new": "false"}, mod)
	if err != nil || saved != disk+"\nnew = false\n" {
		t.Fatalf("last table: %q %v", saved, err)
	}
}
