package namespace

import (
	providerconfig "terraform-provider-snapcd/internal/tests/providerconfig"
	"terraform-provider-snapcd/internal/tests/testdata"
)

var StackCreateConfig = testdata.StackCreateConfig

var NamespaceCreateConfig = testdata.NamespaceCreateConfig

var NamespaceUpdateConfig = StackCreateConfig + providerconfig.AppendRandomString(`
resource "snapcd_namespace" "this" {
  name                      = "somevalue%s"
  stack_id			     		    = snapcd_stack.this.id
  default_apply_approval_threshold = 2
  default_state_migration_approval_threshold = 2
}

`)

// A Namespace at the top level with one inside it, written without a Stack.
var NamespaceNestedConfig = providerconfig.AppendRandomString(`
resource "snapcd_namespace" "top" {
  name = "nestedtop%s"
}
`) + providerconfig.AppendRandomString(`
resource "snapcd_namespace" "inner" {
  name                = "nestedinner%s"
  parent_namespace_id = snapcd_namespace.top.id
}
`)

// NamespaceCreateConfig with stack_id replaced by parent_namespace_id and nothing else changed.
var NamespaceByParentConfig = StackCreateConfig + providerconfig.AppendRandomString(`

resource "snapcd_namespace" "this" {
  name                             = "somevalue%s"
  parent_namespace_id              = snapcd_stack.this.id
  default_apply_approval_threshold = 1
}
`)

// A Namespace with one of each kind of setting this provider version added.
var NamespaceNewSettingsConfig = providerconfig.AppendRandomString(`
resource "snapcd_namespace" "this" {
  name                                         = "newsettings%s"
  default_apply_approval_threshold             = 2
  override_on_apply_approval_threshold         = "OnlyStricter"
  default_engine                               = "OpenTofu"
  override_on_engine                           = "Forbidden"
  default_output_set_downstream_restriction    = "SensitiveOnly"
  default_output_set_downstream_restriction_exemption         = "OwnNamespace"
  override_on_output_set_downstream_restriction = "Forbidden"
  ignore_inherited_hooks                       = true
}
`)

// StackCreateConfig after its Stack has been rewritten as a Namespace, with the move declared.
var StackMovedToNamespaceConfig = providerconfig.AppendRandomString(`
moved {
  from = snapcd_stack.this
  to   = snapcd_namespace.was_stack
}

resource "snapcd_namespace" "was_stack" {
  name = "somevalue%s"

  // What a Stack did: its Modules' Outputs stay inside it unless they are supplied.
  default_output_set_downstream_restriction = "All"
  default_output_set_downstream_restriction_exemption      = "OwnNamespaceAndDescendants"
}`)
