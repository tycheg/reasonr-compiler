package model

import (
	"slices"
	"sort"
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
