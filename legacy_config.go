// Author: NingMeng123
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

type legacyConfigField struct {
	ConfigField
	start, end int
}

var legacyCFGRange = regexp.MustCompile(`\[范围[：:]\s*(-?\d+(?:\.\d+)?)\s*-\s*(-?\d+(?:\.\d+)?)\s*\]`)

func isLegacyConfigKind(kind string) bool {
	return kind == "legacy-ite" || kind == "legacy-itf" || kind == "legacy-extreme"
}

func (a *App) SaveLegacyConfig(kind string, updates map[string]string, revision string) (ConfigResult, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !isLegacyConfigKind(kind) {
		return ConfigResult{}, errors.New(a.text("请选择一个旧版 MITE 配置文件。", "Choose a legacy MITE configuration file."))
	}
	directory, unlock, err := a.lockEditableDirectory()
	if err != nil {
		return ConfigResult{}, err
	}
	defer unlock()
	return updateConfig(directory, kind, revision, func(doc settingsFile, _ modConfigResources) (string, error) {
		return applyLegacyConfigFields(kind, doc.text, updates)
	})
}

func readLegacyConfigFields(kind, text string) ([]ConfigField, error) {
	entries, err := legacyConfigFields(kind, text)
	if err != nil {
		return nil, err
	}
	fields := make([]ConfigField, 0, len(entries))
	for _, entry := range entries {
		fields = append(fields, entry.ConfigField)
	}
	return fields, nil
}

func applyLegacyConfigFields(kind, text string, updates map[string]string) (string, error) {
	if len(updates) == 0 {
		return text, nil
	}
	fields, err := legacyConfigFields(kind, text)
	if err != nil {
		return "", err
	}
	var result strings.Builder
	cursor, matched := 0, 0
	for _, field := range fields {
		value, exists := updates[field.ID]
		if !exists {
			continue
		}
		matched++
		if value == field.Value {
			continue
		}
		replacement, err := formatLegacyConfigValue(field.ConfigField, value, kind != "legacy-extreme")
		if err != nil {
			return "", fmt.Errorf("%s：%w", field.Key, err)
		}
		result.WriteString(text[cursor:field.start])
		result.WriteString(replacement)
		cursor = field.end
	}
	if matched != len(updates) {
		return "", errors.New("表单中的部分配置项已失效，请重新加载")
	}
	if cursor == 0 {
		return text, nil
	}
	result.WriteString(text[cursor:])
	return result.String(), nil
}

func legacyConfigFields(kind, text string) ([]legacyConfigField, error) {
	if kind == "legacy-extreme" {
		return legacyCFGFields(text)
	}
	var document json.RawMessage
	if err := json.Unmarshal([]byte(text), &document); err != nil {
		return nil, err
	}
	if document[0] != '{' {
		return nil, errors.New("JSON 配置的根节点必须是对象")
	}
	source := string(document)
	return appendLegacyJSONFields(nil, source, strings.Index(text, source), nil)
}

type legacyJSONMember struct {
	key, value string
	start, end int
}

func appendLegacyJSONFields(fields []legacyConfigField, object string, offset int, path []string) ([]legacyConfigField, error) {
	decoder := json.NewDecoder(strings.NewReader(object))
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	var children []legacyJSONMember
	var value *legacyJSONMember
	var description string
	seen := make(map[string]bool)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key := token.(string)
		if seen[key] {
			return nil, fmt.Errorf("JSON 配置包含重复的键 %q", key)
		}
		seen[key] = true
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return nil, err
		}
		end := offset + int(decoder.InputOffset())
		member := legacyJSONMember{key: key, value: string(raw), start: end - len(raw), end: end}
		switch key {
		case "value":
			value = &member
		case "_comment", "comment":
			if parsed, ok := decodeLegacyJSONString(member.value); ok {
				description = parsed
			}
		default:
			if raw[0] == '{' {
				children = append(children, member)
			}
		}
	}
	if value != nil && len(path) != 0 {
		field := ConfigField{
			ID: configFieldID(nil, path), Key: path[len(path)-1],
			Section: strings.Join(path[:len(path)-1], " / "), Description: description,
			Type: legacyLiteralType(value.value), Value: value.value,
		}
		if decoded, ok := decodeLegacyJSONString(value.value); ok {
			field.Type, field.Value = "string", decoded
		} else if field.Type == "string" {
			field.Type = "raw"
		}
		return append(fields, legacyConfigField{ConfigField: field, start: value.start, end: value.end}), nil
	}
	for _, child := range children {
		var err error
		fields, err = appendLegacyJSONFields(fields, child.value, child.start, append(path, child.key))
		if err != nil {
			return nil, err
		}
	}
	return fields, nil
}

func decodeLegacyJSONString(value string) (string, bool) {
	if !strings.HasPrefix(value, "\"") {
		return "", false
	}
	var decoded string
	err := json.Unmarshal([]byte(value), &decoded)
	return decoded, err == nil
}

func legacyCFGFields(text string) ([]legacyConfigField, error) {
	var fields []legacyConfigField
	var description string
	seen := make(map[string]bool)
	for offset := 0; offset < len(text); {
		start, end := offset, len(text)
		if next := strings.IndexAny(text[start:], "\r\n"); next >= 0 {
			end = start + next
		}
		offset = min(end+1, len(text))
		line := strings.TrimSpace(text[start:end])
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if comment, ok := strings.CutPrefix(line, "//"); ok {
			description = strings.TrimSpace(comment)
			continue
		}
		rawKey, rawValue, ok := strings.Cut(text[start:end], "=")
		key, value := strings.TrimSpace(rawKey), strings.TrimSpace(rawValue)
		if !ok || key == "" {
			return nil, fmt.Errorf("无效的 CFG 配置行 %q", line)
		}
		if seen[key] {
			return nil, fmt.Errorf("CFG 配置包含重复的键 %q", key)
		}
		seen[key] = true
		field := ConfigField{ID: configFieldID(nil, []string{key}), Key: key, Type: legacyLiteralType(value), Value: value, Description: description}
		if bounds := legacyCFGRange.FindStringSubmatch(description); len(bounds) != 0 {
			minimum, minErr := strconv.ParseFloat(bounds[1], 64)
			maximum, maxErr := strconv.ParseFloat(bounds[2], 64)
			if minErr == nil && maxErr == nil && minimum <= maximum {
				field.Min, field.Max = &minimum, &maximum
			}
		}
		valueStart := start + len(rawKey) + 1 + len(rawValue) - len(strings.TrimLeftFunc(rawValue, unicode.IsSpace))
		fields = append(fields, legacyConfigField{ConfigField: field, start: valueStart, end: valueStart + len(value)})
		description = ""
	}
	return fields, nil
}

func legacyLiteralType(value string) string {
	switch value {
	case "true", "false":
		return "bool"
	}
	if _, err := strconv.ParseInt(value, 10, 64); err == nil {
		return "integer"
	}
	if number, err := strconv.ParseFloat(value, 64); err == nil && !math.IsNaN(number) && !math.IsInf(number, 0) {
		return "float"
	}
	return "string"
}

func formatLegacyConfigValue(field ConfigField, value string, asJSON bool) (string, error) {
	literal := strings.TrimSpace(value)
	switch field.Type {
	case "bool":
		if literal != "true" && literal != "false" {
			return "", errors.New("请输入 true 或 false")
		}
	case "integer":
		number, err := strconv.ParseInt(literal, 10, 64)
		if err != nil {
			return "", errors.New("请输入有效的整数")
		}
		literal = strconv.FormatInt(number, 10)
	case "float":
		number, err := strconv.ParseFloat(literal, 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return "", errors.New("请输入有效的数字")
		}
		literal = strconv.FormatFloat(number, 'g', -1, 64)
		if !strings.ContainsAny(literal, ".eE") {
			literal += ".0"
		}
	case "string":
		if asJSON {
			encoded, err := json.Marshal(value)
			return string(encoded), err
		}
		if strings.ContainsAny(value, "\r\n") || literal != value {
			return "", errors.New("请输入一行内容，值的前后不能有空格")
		}
		return value, nil
	default:
		return "", errors.New("请在文件原文中修改此配置项")
	}
	if field.Min != nil && field.Max != nil {
		number, err := strconv.ParseFloat(literal, 64)
		if err == nil && (number < *field.Min || number > *field.Max) {
			return "", fmt.Errorf("请输入 %g 到 %g 之间的数值", *field.Min, *field.Max)
		}
	}
	return literal, nil
}
