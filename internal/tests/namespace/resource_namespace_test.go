// SPDX-License-Identifier: MPL-2.0

package namespace

import (
	"fmt"
	providerconfig "terraform-provider-snapcd/internal/tests/providerconfig"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccResourceNamespace_Create(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + NamespaceCreateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_namespace.this", "id"),
				),
			},
		},
	})
}

func TestAccResourceNamespace_CreateUpdate(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + NamespaceCreateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_namespace.this", "id"),
					resource.TestCheckResourceAttr("snapcd_namespace.this", "default_apply_approval_threshold", "1"),
				),
			},
			{
				Config: providerconfig.ProviderConfig() + NamespaceUpdateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_namespace.this", "id"),
					resource.TestCheckResourceAttr("snapcd_namespace.this", "default_apply_approval_threshold", "2"),
					resource.TestCheckResourceAttr("snapcd_namespace.this", "default_state_migration_approval_threshold", "2"),
				),
			},
		},
	})
}

func TestAccResourceNamespace_Import(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + NamespaceCreateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("snapcd_namespace.this", "id"),
				),
			},
			{
				ResourceName:      "snapcd_namespace.this",
				ImportState:       true,
				ImportStateVerify: true,
				// An import records the parent as parent_namespace_id, whichever the configuration uses.
				ImportStateVerifyIgnore: []string{"stack_id", "parent_namespace_id"},
			},
		},
	})
}

func TestAccResourceNamespace_Nested(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + NamespaceNestedConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("snapcd_namespace.top", "parent_namespace_id"),
					resource.TestCheckNoResourceAttr("snapcd_namespace.top", "stack_id"),
					resource.TestCheckResourceAttrSet("snapcd_namespace.top", "number"),
					resource.TestCheckResourceAttrPair("snapcd_namespace.inner", "parent_namespace_id", "snapcd_namespace.top", "id"),
					resource.TestCheckNoResourceAttr("snapcd_namespace.inner", "stack_id"),
				),
			},
			{
				ResourceName:      "snapcd_namespace.inner",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// A configuration moves from stack_id to parent_namespace_id in place, keeping the Namespace.
func TestAccResourceNamespace_StackIdToParentNamespaceId(t *testing.T) {
	var id string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + NamespaceCreateConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("snapcd_namespace.this", "stack_id", "snapcd_stack.this", "id"),
					resource.TestCheckNoResourceAttr("snapcd_namespace.this", "parent_namespace_id"),
					resource.TestCheckResourceAttrWith("snapcd_namespace.this", "id", func(value string) error {
						id = value
						return nil
					}),
				),
			},
			{
				Config: providerconfig.ProviderConfig() + NamespaceByParentConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("snapcd_namespace.this", "parent_namespace_id", "snapcd_stack.this", "id"),
					resource.TestCheckNoResourceAttr("snapcd_namespace.this", "stack_id"),
					resource.TestCheckResourceAttrWith("snapcd_namespace.this", "id", func(value string) error {
						if value != id {
							return fmt.Errorf("the Namespace was replaced: id %s became %s", id, value)
						}
						return nil
					}),
				),
			},
		},
	})
}

func TestAccResourceNamespace_NewSettings(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + NamespaceNewSettingsConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snapcd_namespace.this", "override_on_apply_approval_threshold", "OnlyStricter"),
					resource.TestCheckResourceAttr("snapcd_namespace.this", "override_on_engine", "Forbidden"),
					resource.TestCheckResourceAttr("snapcd_namespace.this", "default_output_set_downstream_restriction", "SensitiveOnly"),
					resource.TestCheckResourceAttr("snapcd_namespace.this", "default_output_set_downstream_restriction_exemption", "OwnNamespace"),
					resource.TestCheckResourceAttr("snapcd_namespace.this", "ignore_inherited_hooks", "true"),
					resource.TestCheckResourceAttr("snapcd_namespace.this", "ignore_inherited_flags", "false"),
				),
			},
			{
				ResourceName:      "snapcd_namespace.this",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// A moved block turns a Stack into the Namespace of the same id, without destroying anything.
// The one change the plan then makes is the state migration threshold, which a Stack never had
// and a Namespace defaults to 1.
func TestAccResourceNamespace_MovedFromStack(t *testing.T) {
	var id string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerconfig.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerconfig.ProviderConfig() + StackCreateConfig,
				Check: resource.TestCheckResourceAttrWith("snapcd_stack.this", "id", func(value string) error {
					id = value
					return nil
				}),
			},
			{
				Config: providerconfig.ProviderConfig() + StackMovedToNamespaceConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snapcd_namespace.was_stack", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("snapcd_namespace.was_stack", "parent_namespace_id"),
					resource.TestCheckResourceAttrWith("snapcd_namespace.was_stack", "id", func(value string) error {
						if value != id {
							return fmt.Errorf("the Stack was not kept: id %s became %s", id, value)
						}
						return nil
					}),
				),
			},
		},
	})
}
