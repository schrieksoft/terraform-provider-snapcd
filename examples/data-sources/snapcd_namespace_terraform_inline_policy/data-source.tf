data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}
data "snapcd_namespace_terraform_inline_policy" "mypolicy" {
  name         = "mypolicy"
  namespace_id = data.snapcd_namespace.mynamespace.id
}
