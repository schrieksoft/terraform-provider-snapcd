// SPDX-License-Identifier: MPL-2.0

package module

import (
	providerconfig "terraform-provider-snapcd/internal/tests/providerconfig"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResourceModule_Create(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + ModuleCreateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_module.this", "id"),
				),
			},
		},
	})
}

func TestAccResourceModule_CreateUpdate(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + ModuleCreateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_module.this", "id"),
					resource.TestCheckResourceAttr("snapcd_module.this", "apply_approval_threshold", "1"),
					resource.TestCheckResourceAttr("snapcd_module.this", "state_migration_approval_threshold", "1"),
					resource.TestCheckResourceAttr("snapcd_module.this", "output_set_downstream_restriction", "SensitiveOnly"),
				),
			},
			{
				Config: providerconfig.ProviderConfig() + ModuleUpdateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_module.this", "id"),
					resource.TestCheckResourceAttr("snapcd_module.this", "apply_approval_threshold", "2"),
					resource.TestCheckResourceAttr("snapcd_module.this", "state_migration_approval_threshold", "2"),
					resource.TestCheckResourceAttr("snapcd_module.this", "output_set_downstream_restriction", "All"),
				),
			},
		},
	})
}

func TestAccResourceModule_Import(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + ModuleCreateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_module.this", "id"),
				),
			},
			{
				ResourceName:      "snapcd_module.this",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// A switch set under its old name stays on when the configuration moves to the current name.
func TestAccResourceModule_RenamedSwitch(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + ModuleOldSwitchNameConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snapcd_module.this", "ignore_namespace_hooks", "true"),
					resource.TestCheckResourceAttr("snapcd_module.this", "ignore_inherited_hooks", "false"),
					resource.TestCheckResourceAttr("snapcd_module.this", "ignore_inherited_policies", "true"),
					resource.TestCheckResourceAttr("snapcd_module.this", "output_set_downstream_restriction_exemption", "OwnNamespace"),
				),
			},
			{
				Config: providerconfig.ProviderConfig() + ModuleCurrentSwitchNameConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snapcd_module.this", "ignore_namespace_hooks", "false"),
					resource.TestCheckResourceAttr("snapcd_module.this", "ignore_inherited_hooks", "true"),
				),
			},
			{
				ResourceName:      "snapcd_module.this",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
