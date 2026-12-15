// Copyright 2026 Bytedance Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gslice_test

import (
	"reflect"
	"testing"

	"github.com/bytedance/gg/gslice"
)

func TestFlatMapOwnsMappedResults(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input [][]string
		want  []string
	}{
		{"one_result", [][]string{{"a", "b", "c"}}, []string{"a", "b", "c"}},
		{"nil_before", [][]string{nil, {"a", "b", "c"}}, []string{"a", "b", "c"}},
		{"empty_after", [][]string{{"a", "b", "c"}, {}}, []string{"a", "b", "c"}},
		{"empty_around", [][]string{{}, {"a", "b", "c"}, nil}, []string{"a", "b", "c"}},
		{"empty_string_value", [][]string{{"", "b"}}, []string{"", "b"}},
		{"multiple_results", [][]string{{"a", "b"}, {"c"}}, []string{"a", "b", "c"}},
	} {
		t.Run(tc.name+"/output_to_source", func(t *testing.T) {
			input := cloneMappedStrings(tc.input)
			got := gslice.FlatMap(input, func(values []string) []string { return values })
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("FlatMap = %v, want %v", got, tc.want)
			}
			got[0] = "changed output"
			if !reflect.DeepEqual(input, tc.input) {
				t.Fatalf("changing FlatMap output changed mapped input: got %v, want %v", input, tc.input)
			}
		})
		t.Run(tc.name+"/source_to_output", func(t *testing.T) {
			input := cloneMappedStrings(tc.input)
			got := gslice.FlatMap(input, func(values []string) []string { return values })
			for _, values := range input {
				if len(values) != 0 {
					values[0] = "changed source"
					break
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("changing mapped input changed FlatMap output: got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFlatMapEmptyMappedResults(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input [][]string
	}{
		{"nil_input", nil},
		{"empty_input", [][]string{}},
		{"nil_and_empty_results", [][]string{nil, {}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := gslice.FlatMap(tc.input, func(values []string) []string { return values })
			if got == nil || len(got) != 0 {
				t.Fatalf("FlatMap = %#v, want a nonnil empty slice", got)
			}
		})
	}
}

// Give each mutation test its own inputs, including distinct nil and empty slices.
func cloneMappedStrings(input [][]string) [][]string {
	result := make([][]string, len(input))
	for i, values := range input {
		if values != nil {
			result[i] = make([]string, len(values))
			copy(result[i], values)
		}
	}
	return result
}
