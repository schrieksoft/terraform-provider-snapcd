// SPDX-License-Identifier: MPL-2.0

package namespace_input

import (
	"terraform-provider-snapcd/internal/tests/providerconfig"
	"terraform-provider-snapcd/internal/tests/testdata"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var NamespaceInputUnsetCreateConfig = providerconfig.AppendRandomString(`
resource "snapcd_namespace_input_unset" "this" { 
  input_kind 	  = "Param"
  namespace_id 	  = snapcd_namespace.this.id
  name  		  = "somevalue%s"
}
  
`)

func TestAccResourceNamespaceInputUnset_Create(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + testdata.NamespaceCreateConfig + NamespaceInputUnsetCreateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_namespace_input_unset.this", "id"),
				),
			},
		},
	})
}

func TestAccResourceNamespaceInputUnset_CreateUpdate(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + testdata.NamespaceCreateConfig + NamespaceInputUnsetCreateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_namespace_input_unset.this", "id"),
					resource.TestCheckResourceAttr("snapcd_namespace_input_unset.this", "name", providerconfig.AppendRandomString("somevalue%s")),
				),
			},
			{
				Config: providerconfig.ProviderConfig() + testdata.NamespaceCreateConfig + `
resource "snapcd_namespace_input_unset" "this" { 
  input_kind 	  = "Param"
  namespace_id    = snapcd_namespace.this.id
  name  		  = "somevalue%s"
}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_namespace_input_unset.this", "id"),
				),
			},
		},
	})
}

func TestAccResourceNamespaceInputUnset_Import(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + testdata.NamespaceCreateConfig + NamespaceInputUnsetCreateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_namespace_input_unset.this", "id"),
				),
			},
			{
				ResourceName:      "snapcd_namespace_input_unset.this",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
