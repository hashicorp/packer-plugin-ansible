// Copyright IBM Corp. 2013, 2026
// SPDX-License-Identifier: MPL-2.0

package galaxy

import "testing"

func TestRequirementsKeys(t *testing.T) {
	tests := []struct {
		name           string
		data           string
		hasRoles       bool
		hasCollections bool
	}{
		{"block", "---\nroles:\n  - name: a\ncollections:\n  - name: b.c\n", true, true},
		{"roles only", "roles:\n  - name: a\n", true, false},
		{"collections only", "collections:\n  - name: b.c\n", false, true},
		{"json", `{"roles": [{"name": "a"}], "collections": [{"name": "b.c"}]}`, true, true},
		{"indented json", "{\n\t\"collections\": [\n\t\t{\"name\": \"b.c\"}\n\t]\n}\n", false, true},
		{"quoted keys", "\"roles\":\n  - a\n'collections':\n  - b.c\n", true, true},
		{"duplicate keys", "collections:\n  - b.c\ncollections:\n  - d.e\n", false, true},
		{"nested key", "- name: a\n  collections: []\n", false, false},
		{"v1 list", "- src: a\n- src: b\n", false, false},
		{"plain text", "a.role\nb.role\n", false, false},
		{"invalid", "roles: [\n", false, false},
		{"empty", "", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasRoles, hasCollections := RequirementsKeys([]byte(tt.data))
			if hasRoles != tt.hasRoles || hasCollections != tt.hasCollections {
				t.Errorf("RequirementsKeys() = (%t, %t), want (%t, %t)",
					hasRoles, hasCollections, tt.hasRoles, tt.hasCollections)
			}
		})
	}
}
