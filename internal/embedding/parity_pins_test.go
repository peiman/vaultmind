package embedding

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const parityPinInstruction = "run the BGE-M3 parity harness (docs/testing.md, \"BGE-M3 dependency parity\") then update internal/embedding/testdata/parity-verified.txt"

func TestEmbeddingStackMatchesParityVerified(t *testing.T) {
	pins, err := readParityPins()
	require.NoError(t, err)
	workingDir, err := os.Getwd()
	require.NoError(t, err)
	goModPath, err := findGoMod(workingDir)
	require.NoError(t, err)
	actual, err := parseGoModRequirements(goModPath)
	require.NoError(t, err)
	for _, mismatch := range compareParityPins(pins, actual) {
		t.Error(mismatch)
	}
}

func TestParseGoModRequirements(t *testing.T) {
	tests := []struct {
		name string
		text string
		want map[string]string
	}{
		{name: "block and indirect", text: "require (\n\tgithub.com/example/a v1.2.3\n\tgithub.com/example/b v2.0.0 // indirect\n)", want: map[string]string{"github.com/example/a": "v1.2.3", "github.com/example/b": "v2.0.0"}},
		{name: "single line", text: "require github.com/example/a v1.2.3 // indirect\n", want: map[string]string{"github.com/example/a": "v1.2.3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "go.mod")
			require.NoError(t, os.WriteFile(path, []byte(tt.text), 0600))
			got, err := parseGoModRequirements(path)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCompareParityPins(t *testing.T) {
	tests := []struct {
		name     string
		pins     map[string]string
		actual   map[string]string
		contains string
	}{
		{name: "mismatch", pins: map[string]string{"example.com/stack": "v1.0.0"}, actual: map[string]string{"example.com/stack": "v1.1.0"}, contains: "go.mod version v1.1.0, pinned version v1.0.0"},
		{name: "missing module", pins: map[string]string{"example.com/stack": "v1.0.0"}, actual: map[string]string{}, contains: "go.mod version <missing>, pinned version v1.0.0"},
		{name: "match", pins: map[string]string{"example.com/stack": "v1.0.0"}, actual: map[string]string{"example.com/stack": "v1.0.0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := compareParityPins(tt.pins, tt.actual)
			if tt.contains == "" {
				assert.Empty(t, got)
				return
			}
			require.Len(t, got, 1)
			assert.Contains(t, got[0], tt.contains)
			assert.Contains(t, got[0], parityPinInstruction)
		})
	}
}

func readParityPins() (map[string]string, error) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("locating parity pin test")
	}
	return parseParityPins(filepath.Join(filepath.Dir(source), "testdata", "parity-verified.txt"))
}

func parseParityPins(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	pins := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("malformed parity pin line %d: %q", lineNumber, line)
		}
		pins[fields[0]] = fields[1]
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(pins) == 0 {
		return nil, fmt.Errorf("parity pin file is empty")
	}
	return pins, nil
}

func findGoMod(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found from %s", start)
		}
		dir = parent
	}
}

func parseGoModRequirements(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	requirements := make(map[string]string)
	inBlock := false
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := stripGoModComment(strings.TrimSpace(scanner.Text()))
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if line == ")" {
			inBlock = false
			continue
		}
		if strings.HasPrefix(line, "require (") {
			inBlock = true
			continue
		}
		if strings.HasPrefix(line, "require ") {
			addGoModRequirement(requirements, strings.TrimSpace(strings.TrimPrefix(line, "require ")))
			continue
		}
		if inBlock {
			addGoModRequirement(requirements, line)
		}
	}
	return requirements, scanner.Err()
}

func stripGoModComment(line string) string {
	if index := strings.Index(line, "//"); index >= 0 {
		return strings.TrimSpace(line[:index])
	}
	return line
}

func addGoModRequirement(requirements map[string]string, line string) {
	fields := strings.Fields(line)
	if len(fields) >= 2 {
		requirements[fields[0]] = fields[1]
	}
}

func compareParityPins(pins, actual map[string]string) []string {
	mismatches := make([]string, 0)
	for module, pinned := range pins {
		version, ok := actual[module]
		if !ok {
			version = "<missing>"
		}
		if version != pinned {
			mismatches = append(mismatches, fmt.Sprintf("%s: go.mod version %s, pinned version %s; %s", module, version, pinned, parityPinInstruction))
		}
	}
	return mismatches
}
