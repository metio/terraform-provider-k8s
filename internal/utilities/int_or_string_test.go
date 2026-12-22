/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package utilities_test

import (
	"encoding/json"
	"testing"

	"github.com/metio/terraform-provider-k8s/internal/utilities"
	"sigs.k8s.io/yaml"
)

func TestIntOrString_MarshalJSON(t *testing.T) {
	cases := map[string]string{
		"8080":        `8080`,
		"1":           `1`,
		"0":           `0`,
		"-1":          `-1`,
		"2147483647":  `2147483647`,
		"-2147483648": `-2147483648`,
		"2147483648":  `"2147483648"`,
		"-2147483649": `"-2147483649"`,
		"25%":         `"25%"`,
		"http":        `"http"`,
		"0080":        `"0080"`,
		"+1":          `"+1"`,
		" 1":          `" 1"`,
		"-0":          `"-0"`,
		"":            `""`,
	}
	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			actual, err := json.Marshal(utilities.IntOrString(input))
			if err != nil {
				t.Fatalf("marshal %q: %v", input, err)
			}
			if string(actual) != expected {
				t.Errorf("marshal %q: expected %s, got %s", input, expected, actual)
			}
		})
	}
}

func TestIntOrString_UnmarshalJSON(t *testing.T) {
	cases := map[string]utilities.IntOrString{
		`"8080"`: "8080",
		`8080`:   "8080",
		`"25%"`:  "25%",
		`-1`:     "-1",
	}
	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			var actual utilities.IntOrString
			if err := json.Unmarshal([]byte(input), &actual); err != nil {
				t.Fatalf("unmarshal %s: %v", input, err)
			}
			if actual != expected {
				t.Errorf("unmarshal %s: expected %q, got %q", input, expected, actual)
			}
		})
	}
	for _, input := range []string{`true`, `{}`, `[1]`, `1.5`} {
		t.Run(input, func(t *testing.T) {
			var actual utilities.IntOrString
			if err := json.Unmarshal([]byte(input), &actual); err == nil {
				t.Errorf("unmarshal %s: expected an error, got %q", input, actual)
			}
		})
	}
}

func TestIntOrString_YAML(t *testing.T) {
	type model struct {
		Value *utilities.IntOrString `json:"value,omitempty"`
	}
	ptr := func(s string) *utilities.IntOrString {
		v := utilities.IntOrString(s)
		return &v
	}
	cases := map[string]struct {
		input    model
		expected string
	}{
		"nil":     {input: model{}, expected: "{}\n"},
		"number":  {input: model{Value: ptr("8080")}, expected: "value: 8080\n"},
		"percent": {input: model{Value: ptr("25%")}, expected: "value: 25%\n"},
		"zeros":   {input: model{Value: ptr("0080")}, expected: "value: \"0080\"\n"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			actual, err := yaml.Marshal(tc.input)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(actual) != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, actual)
			}
		})
	}
}
