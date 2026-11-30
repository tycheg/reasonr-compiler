package model

import (
	"slices"
	"sort"
	"strings"
	"sync"
)

// ValidPermission reports whether name is a permission or a group of
// permissions of the schema (plan 0029).
func (s *Schema) ValidPermission(name string) bool {
	if i := sort.SearchStrings(s.Permissions, name); i < len(s.Permissions) && s.Permissions[i] == name {
		return true
	}
	return s.PermissionGroup(name) != nil
}

// PermissionGroup returns the group of permissions by name, or nil.
func (s *Schema) PermissionGroup(name string) *PermissionGroup {
	for i := range s.PermissionGroups {
		if s.PermissionGroups[i].Name == name {
			return &s.PermissionGroups[i]
		}
	}
	return nil
}

// ValidScope reports whether name is a scope of the schema.
func (s *Schema) ValidScope(name string) bool {
	for i := range s.Scopes {
		if s.Scopes[i].Name == name {
			return true
		}
	}
	return false
}

// Permits reports whether holding the permissions and groups held admits
// method m of type t: by the method's path, or by its old name (was), so
// roles saved before a rename keep it.
func (s *Schema) Permits(held map[string]bool, t *TypeInfo, m *MethodInfo) bool {
	want := t.Name + "." + m.Name
	old := ""
	if m.Was != "" {
		old = t.Name + "." + m.Was
	}
	if held[want] || old != "" && held[old] {
		return true
	}
	for _, g := range s.PermissionGroups {
		if held[g.Name] && slices.Contains(g.Permissions, want) {
			return true
		}
	}
	return false
}

// nativeTypes are the codecs of native modules' types (plan 0030): "H3.Cell" → a check of the canonical string.
var nativeTypes sync.Map

// RegisterNativeType links the check of native type name's canonical
// string ("H3.Cell"); a native module's package calls it in init.
func RegisterNativeType(name string, valid func(string) bool) { nativeTypes.Store(name, valid) }

// NativeTypes lists the linked native types.
func NativeTypes() []string {
	var out []string
	nativeTypes.Range(func(k, _ any) bool {
		out = append(out, k.(string))
		return true
	})
	sort.Strings(out)
	return out
}

// ValidNative reports whether s is a value of native type format ("native:H3.Cell").
func ValidNative(format, s string) bool {
	v, ok := nativeTypes.Load(strings.TrimPrefix(format, FormatNative))
	return !ok || v.(func(string) bool)(s)
}
