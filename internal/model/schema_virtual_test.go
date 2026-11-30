package model

import "testing"

// TestVirtualNotStored: a virtual type holds code only (plan 0026).
func TestVirtualNotStored(t *testing.T) {
	p := TypeInfo{Kind: TypeProjection, ID: IDUUID}
	if !p.Stored() {
		t.Fatal("a projection is stored")
	}
	p.Virtual = true
	if p.Stored() {
		t.Fatal("a virtual projection is stored")
	}
}
