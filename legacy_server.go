// Author: NingMeng123
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

const (
	legacyJavaMajor = 17
	modernJavaMajor = 21
)

var legacyLauncherName = regexp.MustCompile(`(?i)^(?:1\.6\.4-)?mite-hds[_-]fmlv([0-9]+(?:\.[0-9]+){1,3}(?:[-.][a-z0-9]+)*)\.jar$`)

// The FishModLoader launcher and the separate Minecraft server JAR are both required.
func legacyServerJar(directory string) string {
	if directory == "" || !regularFile(filepath.Join(directory, "MITE-HDS.jar")) {
		return ""
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return ""
	}
	var launcher, version string
	for _, entry := range entries {
		match := legacyLauncherName.FindStringSubmatch(entry.Name())
		if match != nil && entry.Type().IsRegular() && (launcher == "" || compareServerPackVersions(match[1], version) > 0) {
			launcher, version = entry.Name(), match[1]
		}
	}
	return launcher
}

func serverJavaMajor(directory string) int {
	if legacyServerJar(directory) != "" {
		return legacyJavaMajor
	}
	return modernJavaMajor
}

func (s *Session) runLegacyServer(directory, javaPath, launcher string) error {
	java, err := s.findJava(directory, javaPath, legacyJavaMajor)
	if err != nil {
		return err
	}
	s.logServerJava(java, legacyJavaMajor)
	minimum, maximum, err := readMemory(directory)
	if err != nil {
		return fmt.Errorf(s.text("无法读取内存配置。%w", "Could not read memory settings. %w"), err)
	}
	args := append(append([]string(nil), javaOutputArgs...), "-Dfile.encoding=UTF-8",
		heapArgument("-Xms", minimum), heapArgument("-Xmx", maximum),
		"-XX:+UseG1GC", "-XX:MaxGCPauseMillis=50", "-jar", launcher, "--nogui")
	s.mu.Lock()
	s.legacy = true
	s.mu.Unlock()
	return s.runServerProcess(java, directory, args)
}
