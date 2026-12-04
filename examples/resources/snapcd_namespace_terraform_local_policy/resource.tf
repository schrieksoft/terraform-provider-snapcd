resource "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}

resource "snapcd_namespace_terraform_local_policy" "mypolicy" {
  name         = "mypolicy"
  namespace_id = snapcd_namespace.mynamespace.id

  path = "/etc/snapcd/policies/terraform-baseline"
}
