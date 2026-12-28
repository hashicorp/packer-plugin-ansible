// Copyright IBM Corp. 2013, 2026
// SPDX-License-Identifier: MPL-2.0

// Package galaxy contains Ansible Galaxy helpers shared by the provisioners.
package galaxy

import "gopkg.in/yaml.v3"

// RequirementsKeys reports whether a requirements file has top-level "roles"
// and "collections" keys. The file is parsed as YAML, so any layout YAML allows
// (including JSON) is recognized. Both are false for the v1 list format and for
// files which cannot be parsed.
func RequirementsKeys(data []byte) (hasRoles, hasCollections bool) {
	// Decode into a node, which tolerates duplicate keys as Ansible does.
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil || len(doc.Content) == 0 {
		return false, false
	}

	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return false, false
	}

	// The content of a mapping node alternates between keys and values.
	for i := 0; i < len(root.Content); i += 2 {
		switch root.Content[i].Value {
		case "roles":
			hasRoles = true
		case "collections":
			hasCollections = true
		}
	}

	return hasRoles, hasCollections
}
