// Author: NingMeng123
package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegacyJSONConfigEditsOnlyWrappedValues(t *testing.T) {
	original := " {\r\n" +
		"  \"config_version\": 1,\r\n" +
		"  \"玩法\": {\"比例\": {\"value\": 0.5, \"_comment\": \"倍率\"}, " +
		"\"开/关\": {\"comment\": \"说明\", \"value\": false, \"useSlider\": false}, " +
		"\"模式\": {\"value\": \"NORMAL\"}}\r\n}\r\n"
	fields, err := readLegacyConfigFields("legacy-ite", original)
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != 3 || fields[0].Type != "float" || fields[0].Description != "倍率" ||
		fields[1].ID != "/玩法/开~1关" || fields[1].Type != "bool" || fields[1].Description != "说明" ||
		fields[2].Type != "string" || fields[2].Value != "NORMAL" {
		t.Fatalf("unexpected fields: %+v", fields)
	}
	edited, err := applyLegacyConfigFields("legacy-ite", original, map[string]string{
		"/玩法/比例": "2", "/玩法/开~1关": "true", "/玩法/模式": "新模式 \"2\"",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer(
		"\"value\": 0.5", "\"value\": 2.0",
		"\"value\": false", "\"value\": true",
		"\"NORMAL\"", "\"新模式 \\\"2\\\"\"",
	).Replace(original)
	if edited != want {
		t.Fatalf("non-value content or JSON types changed:\ngot  %q\nwant %q", edited, want)
	}
	if _, err := applyLegacyConfigFields("legacy-ite", original, map[string]string{"/removed": "1"}); err == nil {
		t.Fatal("accepted a stale field ID")
	}
}

func TestLegacyCFGConfigKeepsCommentsAndValidatesBounds(t *testing.T) {
	original := "// 服务器配置\r\n\r\n// 刷怪概率 [范围：0-100]\r\nspawnChance=1\r\n// 开启生成\r\nspawn=true\r\n"
	fields, err := readLegacyConfigFields("legacy-extreme", original)
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != 2 || fields[0].Type != "integer" || fields[0].Min == nil || *fields[0].Min != 0 ||
		fields[0].Max == nil || *fields[0].Max != 100 || fields[1].Type != "bool" || fields[1].Description != "开启生成" {
		t.Fatalf("unexpected fields: %+v", fields)
	}
	edited, err := applyLegacyConfigFields("legacy-extreme", original, map[string]string{"/spawnChance": "20", "/spawn": "false"})
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.NewReplacer("spawnChance=1", "spawnChance=20", "spawn=true", "spawn=false").Replace(original); edited != want {
		t.Fatalf("unexpected CFG: %q", edited)
	}
	if _, err := applyLegacyConfigFields("legacy-extreme", original, map[string]string{"/spawnChance": "101"}); err == nil {
		t.Fatal("accepted an out-of-range CFG value")
	}
}

func TestLegacyAppConfigWritesAndKeepsNumericDifficulty(t *testing.T) {
	directory := t.TempDir()
	for name, content := range map[string]string{
		"1.6.4-MITE-HDS_FMLv3.4.2.jar": "",
		"MITE-HDS.jar":                 "",
		"server.properties":            "gamemode=0\ndifficulty=1\n",
	} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(directory, "config"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "config", "MITE-ITF-Reborn.json")
	if err := os.WriteFile(path, []byte(`{"测试":{"value":false,"comment":"说明"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	app := &App{directory: directory, session: NewSession()}
	config, err := app.ReadConfig("legacy-itf")
	if err != nil {
		t.Fatal(err)
	}
	saved, err := app.SaveLegacyConfig("legacy-itf", map[string]string{"/测试": "true"}, config.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Text != `{"测试":{"value":true,"comment":"说明"}}` {
		t.Fatalf("unexpected JSON after form save: %q", saved.Text)
	}
	if _, err := app.SaveConfig("legacy-itf", "{ invalid", saved.Revision); err == nil {
		t.Fatal("allowed malformed JSON to overwrite the configuration")
	}
	if _, err := app.SaveLegacyConfig("legacy-itf", map[string]string{"/测试": "false"}, config.Revision); !errors.Is(err, errConfigConflict) {
		t.Fatalf("stale save got %v, want a revision conflict", err)
	}
	server, err := app.ReadConfig("server")
	if err != nil {
		t.Fatal(err)
	}
	saved, err = app.SaveProperties(map[string]string{"gamemode": "2", "difficulty": "0"}, server.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Properties["gamemode"] != "2" || saved.Properties["difficulty"] != "3" {
		t.Fatalf("legacy properties have unexpected settings: %v", saved.Properties)
	}
}
