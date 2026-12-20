// SPDX-License-Identifier: MPL-2.0

package module

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRenamedSwitchIsSentOnceUnderItsCurrentName(t *testing.T) {
	data := moduleModel{
		IgnoreNamespaceHooks:      types.BoolValue(true),
		IgnoreInheritedHooks:      types.BoolValue(false),
		IgnoreNamespaceFlags:      types.BoolValue(false),
		IgnoreInheritedFlags:      types.BoolValue(true),
		IgnoreNamespaceExtraFiles: types.BoolValue(false),
		IgnoreInheritedExtraFiles: types.BoolValue(false),
	}
	sent := map[string]interface{}{}

	sendRenamedSwitches(&data, sent)

	if sent["IgnoreInheritedHooks"] != true || sent["IgnoreInheritedFlags"] != true || sent["IgnoreInheritedExtraFiles"] != false {
		t.Fatalf("unexpected: %v", sent)
	}
	if len(sent) != 3 {
		t.Fatalf("an old name was sent: %v", sent)
	}
}

func TestRenamedSwitchKeepsTheAttributeTheConfigurationUsed(t *testing.T) {
	before := moduleModel{IgnoreNamespaceHooks: types.BoolValue(true), IgnoreInheritedHooks: types.BoolValue(false)}
	data := before
	data.IgnoreInheritedHooks = types.BoolValue(true) // what the server answers

	settleRenamedSwitches(&data, before)

	if !data.IgnoreNamespaceHooks.ValueBool() || data.IgnoreInheritedHooks.ValueBool() {
		t.Fatalf("old %v, current %v", data.IgnoreNamespaceHooks, data.IgnoreInheritedHooks)
	}
}

func TestRenamedSwitchChangedOnTheServerShowsOnTheCurrentAttribute(t *testing.T) {
	before := moduleModel{IgnoreNamespaceHooks: types.BoolValue(true), IgnoreInheritedHooks: types.BoolValue(false)}
	data := before
	data.IgnoreInheritedHooks = types.BoolValue(false)

	settleRenamedSwitches(&data, before)

	if data.IgnoreNamespaceHooks.ValueBool() || data.IgnoreInheritedHooks.ValueBool() {
		t.Fatalf("old %v, current %v", data.IgnoreNamespaceHooks, data.IgnoreInheritedHooks)
	}
}

func TestRenamedSwitchOnImportLandsOnTheCurrentAttribute(t *testing.T) {
	data := moduleModel{IgnoreInheritedHooks: types.BoolValue(true)}

	settleRenamedSwitches(&data, moduleModel{})

	if data.IgnoreNamespaceHooks.IsNull() || data.IgnoreNamespaceHooks.ValueBool() || !data.IgnoreInheritedHooks.ValueBool() {
		t.Fatalf("old %v, current %v", data.IgnoreNamespaceHooks, data.IgnoreInheritedHooks)
	}
	if data.IgnoreNamespaceFlags.IsNull() || data.IgnoreInheritedFlags.IsNull() {
		t.Fatalf("a switch was left null")
	}
}
