data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}
data "snapcd_module" "mymodule" {
  name         = "mymodule"
  namespace_id = data.snapcd_namespace.mynamespace.id
}
data "snapcd_module_terraform_remote_policy" "mypolicy" {
  name      = "mypolicy"
  module_id = data.snapcd_module.mymodule.id
}
