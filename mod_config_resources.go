// Author: NingMeng123
package main

import (
	"archive/zip"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type modConfigResources struct {
	defaults string
	entries  []tomlFormField
	labels   map[string]map[string]string
}

func (mod modConfigResources) revision(disk string) string {
	if mod.defaults == "" {
		return disk
	}
	return revisionFor([]byte(disk + "\n" + mod.defaults))
}

func loadModConfigResources(root *os.Root, kind string) modConfigResources {
	namespace := "mite"
	if kind == "ite" {
		namespace = "modern_ite"
	} else if kind != "mite" {
		return modConfigResources{}
	}
	files, _ := fs.ReadDir(root.FS(), "mods")
	// Try the usual filenames first. The declared mod ID also identifies renamed JARs.
	preferred, other := []string{}, []string{}
	for _, entry := range files {
		name := strings.ToLower(entry.Name())
		if !entry.Type().IsRegular() || !strings.HasSuffix(name, ".jar") {
			continue
		}
		if strings.Contains(name, "mite") {
			preferred = append(preferred, entry.Name())
		} else {
			other = append(other, entry.Name())
		}
	}
	for _, name := range append(preferred, other...) {
		if resources, found := readModConfigJar(root, name, namespace); found {
			return resources
		}
	}
	return modConfigResources{}
}

func readModConfigJar(root *os.Root, name, namespace string) (modConfigResources, bool) {
	var mod modConfigResources
	file, err := root.Open(filepath.Join("mods", name))
	if err != nil {
		return mod, false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxServerPackFileBytes {
		return mod, false
	}
	jar, err := zip.NewReader(file, info.Size())
	if err != nil || !slices.Contains(miteJarModIDs(jar), namespace) {
		return mod, false
	}
	data := readModConfigResource(jar, namespace+"/gameplay-defaults.toml")
	if len(data) != 0 {
		if layout, err := parseTOMLForm(string(data)); err == nil && len(layout.fields) != 0 {
			mod.defaults, mod.entries = string(data), layout.fields
		}
	}
	mod.labels = make(map[string]map[string]string)
	for language, locale := range map[string]string{"zh-CN": "zh_cn", "en": "en_us"} {
		labels := make(map[string]string)
		// ITE also ships a separate language table. Standard assets take precedence.
		for _, path := range []string{namespace + "/config-lang-" + locale + ".json", "assets/" + namespace + "/lang/" + locale + ".json"} {
			data := readModConfigResource(jar, path)
			var entries map[string]json.RawMessage
			if json.Unmarshal(data, &entries) != nil {
				continue
			}
			for key, value := range entries {
				short, ok := strings.CutPrefix(key, namespace+".config.")
				var translation string
				if ok && json.Unmarshal(value, &translation) == nil && translation != "" {
					labels[short] = translation
				}
			}
		}
		if len(labels) > 0 {
			mod.labels[language] = labels
		}
	}
	return mod, true
}

func readModConfigResource(jar *zip.Reader, path string) []byte {
	const limit = 4 << 20
	for _, entry := range jar.File {
		if entry.Name != path || entry.UncompressedSize64 > limit {
			continue
		}
		reader, err := entry.Open()
		if err != nil {
			return nil
		}
		defer reader.Close()
		data, err := io.ReadAll(io.LimitReader(reader, limit+1))
		if err == nil && len(data) <= limit {
			return data
		}
	}
	return nil
}
