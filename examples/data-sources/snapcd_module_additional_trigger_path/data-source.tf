data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}
data "snapcd_module" "mymodule" {
  name         = "mymodule"
  namespace_id = data.snapcd_namespace.mynamespace.id
}
data "snapcd_module_additional_trigger_path" "mytriggerpath" {
  path      = "shared/scripts"
  module_id = data.snapcd_module.mymodule.id
}
