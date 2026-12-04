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
