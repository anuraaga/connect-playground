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

package authserver_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"connectrpc.com/playground/auth/internal/authserver"
	authv1 "connectrpc.com/playground/auth/internal/gen/playground/auth/v1"
	"connectrpc.com/playground/auth/internal/keystore"
	"github.com/stretchr/testify/require"
)

const testAPIKeysYAML = `
keys:
  "sk-ada":
    id: "user_ada"
    display_name: "Ada"
    avatar_url: "🧮"
    tagline: "a precise, analytical mind who likes to ask why"
`

func newTestServer(t *testing.T) *authserver.Server {
	t.Helper()
	store, err := keystore.Parse([]byte(testAPIKeysYAML))
	require.NoError(t, err)
	return authserver.NewServer(authserver.WithKeystore(store))
}

func TestAuthenticateSuccess(t *testing.T) {
	t.Parallel()
	server := newTestServer(t)

	req := connect.NewRequest(&authv1.AuthenticateRequest{})
	req.Header().Set("Authorization", "sk-ada")
	resp, err := server.Authenticate(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, "user_ada", resp.Msg.GetProfile().GetId())
	require.Equal(t, "Ada", resp.Msg.GetProfile().GetDisplayName())
	require.Equal(t, "🧮", resp.Msg.GetProfile().GetAvatarUrl())
}

func TestAuthenticateUnknownKey(t *testing.T) {
	t.Parallel()
	server := newTestServer(t)

	tests := []struct {
		name   string
		apiKey string
	}{
		{name: "unknown key", apiKey: "sk-nobody"},
		{name: "empty key", apiKey: ""},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			req := connect.NewRequest(&authv1.AuthenticateRequest{})
			if testCase.apiKey != "" {
				req.Header().Set("Authorization", testCase.apiKey)
			}
			_, err := server.Authenticate(context.Background(), req)
			require.Error(t, err)
			var connectErr *connect.Error
			require.ErrorAs(t, err, &connectErr)
			require.Equal(t, connect.CodeUnauthenticated, connectErr.Code())
		})
	}
}
