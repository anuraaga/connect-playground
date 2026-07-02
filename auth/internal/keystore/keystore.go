// Copyright 2026 The Connect Playground Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package keystore parses and serves API key → Profile mappings from
// apikeys.yaml content.
package keystore

import (
	"fmt"

	authv1 "connectrpc.com/playground/auth/internal/gen/playground/auth/v1"
	"gopkg.in/yaml.v3"
)

// yamlProfile is the YAML representation of a single profile entry.
type yamlProfile struct {
	ID          string `yaml:"id"`
	DisplayName string `yaml:"display_name"`
	AvatarURL   string `yaml:"avatar_url"`
	Tagline     string `yaml:"tagline"`
}

// yamlFile is the top-level YAML structure for apikeys.yaml.
type yamlFile struct {
	Keys map[string]yamlProfile `yaml:"keys"`
}

// Keystore maps raw API keys to their resolved profiles.
type Keystore struct {
	profiles map[string]*authv1.Profile
}

// Parse decodes apikeys.yaml content into a populated Keystore.
func Parse(data []byte) (*Keystore, error) {
	var yamlData yamlFile
	if err := yaml.Unmarshal(data, &yamlData); err != nil {
		return nil, fmt.Errorf("parse api keys: %w", err)
	}
	profiles := make(map[string]*authv1.Profile, len(yamlData.Keys))
	for key, yamlEntry := range yamlData.Keys {
		profiles[key] = &authv1.Profile{
			Id:          yamlEntry.ID,
			DisplayName: yamlEntry.DisplayName,
			AvatarUrl:   yamlEntry.AvatarURL,
			Tagline:     yamlEntry.Tagline,
		}
	}
	return &Keystore{profiles: profiles}, nil
}

// Lookup returns the Profile for the given API key. The second return value
// is false when the key is not found.
func (k *Keystore) Lookup(apiKey string) (*authv1.Profile, bool) {
	profile, ok := k.profiles[apiKey]
	return profile, ok
}
