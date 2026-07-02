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

package keystore_test

import (
	"testing"

	"connectrpc.com/playground/auth/internal/keystore"
	"github.com/stretchr/testify/require"
)

const testYAML = `
keys:
  "sk-test":
    id: "user_test"
    display_name: "Test User"
    avatar_url: "🧪"
    tagline: "a curious tester"
  "sk-other":
    id: "user_other"
    display_name: "Other User"
    avatar_url: "🔬"
    tagline: "another tester"
`

func TestKeystore(t *testing.T) {
	t.Parallel()
	store, err := keystore.Parse([]byte(testYAML))
	require.NoError(t, err)

	tests := []struct {
		name        string
		key         string
		wantFound   bool
		wantID      string
		wantDisplay string
	}{
		{
			name:        "known key sk-test",
			key:         "sk-test",
			wantFound:   true,
			wantID:      "user_test",
			wantDisplay: "Test User",
		},
		{
			name:        "known key sk-other",
			key:         "sk-other",
			wantFound:   true,
			wantID:      "user_other",
			wantDisplay: "Other User",
		},
		{
			name:      "unknown key",
			key:       "sk-nobody",
			wantFound: false,
		},
		{
			name:      "empty key",
			key:       "",
			wantFound: false,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			profile, ok := store.Lookup(testCase.key)
			require.Equal(t, testCase.wantFound, ok)
			if testCase.wantFound {
				require.NotNil(t, profile)
				require.Equal(t, testCase.wantID, profile.GetId())
				require.Equal(t, testCase.wantDisplay, profile.GetDisplayName())
			} else {
				require.Nil(t, profile)
			}
		})
	}
}

func TestKeystoreParseInvalid(t *testing.T) {
	t.Parallel()
	_, err := keystore.Parse([]byte("keys: [this is not a map"))
	require.Error(t, err)
}
