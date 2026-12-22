// Package evals is the Test product: it loads cases, runs them against models, scores the answers and applies the quality gate.
package evals

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Expect says what a good answer looks like.
// Type: exact, contains, not_contains, regex, json_keys.
type Expect struct {
	Type  string   `json:"type"`
	Value string   `json:"value,omitempty"`
	Keys  []string `json:"keys,omitempty"`
}

type Case struct {
	ID     string `json:"id"`
	Input  string `json:"input"`
	Expect Expect `json:"expect"`
}

type Suite struct {
	Name  string `json:"name"`
	Cases []Case `json:"cases"`
}

// LoadSuite reads a JSON suite file and checks it is usable.
func LoadSuite(path string) (Suite, error) {
	var s Suite
	b, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s: %w", path, err)
	}
	if len(s.Cases) == 0 {
		return s, fmt.Errorf("%s: no cases", path)
	}
	seen := map[string]bool{}
	for i, c := range s.Cases {
		if c.ID == "" || c.Input == "" {
			return s, fmt.Errorf("case %d: id and input are required", i+1)
		}
		if seen[c.ID] {
			return s, fmt.Errorf("duplicate case id %q", c.ID)
		}
		seen[c.ID] = true
		if _, err := Check(c.Expect, ""); err != nil && strings.HasPrefix(err.Error(), "bad rule") {
			return s, fmt.Errorf("case %q: %w", c.ID, err)
		}
	}
	return s, nil
}

// Check scores one answer. The string is the reason when it fails. A non-nil error means the rule itself is bad.
func Check(e Expect, out string) (bool, error) {
	switch e.Type {
	case "exact":
		return strings.TrimSpace(out) == strings.TrimSpace(e.Value), nil
	case "contains":
		return strings.Contains(strings.ToLower(out), strings.ToLower(e.Value)), nil
	case "not_contains":
		return !strings.Contains(strings.ToLower(out), strings.ToLower(e.Value)), nil
	case "regex":
		re, err := regexp.Compile(e.Value)
		if err != nil {
			return false, fmt.Errorf("bad rule: regex: %w", err)
		}
		return re.MatchString(out), nil
	case "json_keys":
		if len(e.Keys) == 0 {
			return false, fmt.Errorf("bad rule: json_keys needs keys")
		}
		var m map[string]any
		if json.Unmarshal([]byte(extractJSON(out)), &m) != nil {
			return false, nil
		}
		for _, k := range e.Keys {
			if _, ok := m[k]; !ok {
				return false, nil
			}
		}
		return true, nil
	}
	return false, fmt.Errorf("bad rule: unknown type %q", e.Type)
}

// extractJSON pulls the first {...} block out of an answer, so models that wrap JSON in prose still work.
func extractJSON(s string) string {
	i, j := strings.Index(s, "{"), strings.LastIndex(s, "}")
	if i < 0 || j < i {
		return s
	}
	return s[i : j+1]
}
