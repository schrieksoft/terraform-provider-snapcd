// A Namespace at the top level.
resource "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}

// A Namespace inside it. Modules here take their defaults, inputs and supplies from both.
resource "snapcd_namespace" "payments" {
  name                = "payments"
  parent_namespace_id = snapcd_namespace.mynamespace.id
}

// A default that the Namespaces and Modules below may raise, but not lower.
resource "snapcd_namespace" "production" {
  name                                 = "production"
  default_apply_approval_threshold     = 2
  override_on_apply_approval_threshold = "OnlyStricter"
}
