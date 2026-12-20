// SPDX-License-Identifier: MPL-2.0

package namespace

import (
	providerconfig "terraform-provider-snapcd/internal/tests/providerconfig"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDataSourceNamespace(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + NamespaceCreateConfig + `
data "snapcd_namespace" "this" {
	name 	  = snapcd_namespace.this.name
	stack_id  = snapcd_stack.this.id
}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.snapcd_namespace.this", "id"),
				),
			},
		},
	})
}

func TestAccDataSourceNamespace_ByNumberParentAndTopLevelName(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + NamespaceNestedConfig + `
data "snapcd_namespace" "by_number" {
	number = snapcd_namespace.inner.number
}

data "snapcd_namespace" "by_parent" {
	name                = snapcd_namespace.inner.name
	parent_namespace_id = snapcd_namespace.top.id
}

data "snapcd_namespace" "top_level" {
	name = snapcd_namespace.top.name
}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.snapcd_namespace.by_number", "id", "snapcd_namespace.inner", "id"),
					resource.TestCheckResourceAttrPair("data.snapcd_namespace.by_number", "name", "snapcd_namespace.inner", "name"),
					resource.TestCheckResourceAttrPair("data.snapcd_namespace.by_parent", "id", "snapcd_namespace.inner", "id"),
					resource.TestCheckResourceAttrPair("data.snapcd_namespace.top_level", "id", "snapcd_namespace.top", "id"),
				),
			},
		},
	})
}
