/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import "testing"

func TestGetIdFromString(t *testing.T) {
	tests := []struct {
		input   string
		want    int
		wantErr bool
	}{
		{input: "", want: 0},
		{input: "0", want: 0},
		{input: "1000", want: 1000},
		{input: "65535", want: 65535},
		{input: "100000", want: 100000},
		{input: "1000680000", want: 1000680000},
		{input: "2147483647", want: 2147483647},
		{input: "2147483648", wantErr: true},
		{input: "-1", wantErr: true},
		{input: "abc", wantErr: true},
	}
	for _, tc := range tests {
		got, err := getIdFromString(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Errorf("getIdFromString(%q) = %d, want error", tc.input, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("getIdFromString(%q) returned unexpected error: %v", tc.input, err)
			continue
		}
		if got != tc.want {
			t.Errorf("getIdFromString(%q) = %d, want %d", tc.input, got, tc.want)
		}
	}
}
