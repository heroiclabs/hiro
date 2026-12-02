// Copyright 2026 Heroic Labs & Contributors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package hiro

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

var upperSnakeBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// serviceAliases returns the aliases of every method in the named service, keyed by method name.
func serviceAliases(t *testing.T, service string) map[string][]string {
	t.Helper()
	sd := File_hiro_proto.Services().ByName(protoreflect.Name(service))
	if sd == nil {
		t.Fatalf("service %q not found in hiro.proto", service)
	}
	aliases := make(map[string][]string, sd.Methods().Len())
	for i := 0; i < sd.Methods().Len(); i++ {
		md := sd.Methods().Get(i)
		opts, _ := md.Options().(*descriptorpb.MethodOptions)
		aliases[string(md.Name())] = proto.GetExtension(opts, E_Aliases).([]string)
	}
	return aliases
}

func TestServiceMethodsHaveMatchingAliases(t *testing.T) {
	prefixes := map[string]string{"HiroService": "RPC_ID_", "HiroSocketService": "RPC_SOCKET_ID_"}
	seen := make(map[string]string)
	for service, prefix := range prefixes {
		for method, aliases := range serviceAliases(t, service) {
			if len(aliases) != 1 {
				t.Errorf("%s.%s: expected exactly one alias, got %v", service, method, aliases)
				continue
			}
			want := prefix + strings.ToUpper(upperSnakeBoundary.ReplaceAllString(method, "${1}_${2}"))
			if aliases[0] != want {
				t.Errorf("%s.%s: alias %q does not match method name, expected %q", service, method, aliases[0], want)
			}
			if other, ok := seen[aliases[0]]; ok {
				t.Errorf("%s.%s: alias %q already used by %s", service, method, aliases[0], other)
			}
			seen[aliases[0]] = service + "." + method
		}
	}
}

func TestDebugRpcIdsListsEveryDebugRpc(t *testing.T) {
	var want []string
	for _, aliases := range serviceAliases(t, "HiroService") {
		for _, alias := range aliases {
			if strings.Contains(alias, "_DEBUG_") {
				want = append(want, alias)
			}
		}
	}
	got := slices.Clone(debugRpcIds)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("debugRpcIds = %v, expected %v", got, want)
	}
}

func TestStoragePersonalizerUploadRpcIdIsAnAlias(t *testing.T) {
	for _, aliases := range serviceAliases(t, "HiroService") {
		if slices.Contains(aliases, storagePersonalizerUploadRpcId) {
			return
		}
	}
	t.Errorf("%q is not an alias of any HiroService method", storagePersonalizerUploadRpcId)
}
