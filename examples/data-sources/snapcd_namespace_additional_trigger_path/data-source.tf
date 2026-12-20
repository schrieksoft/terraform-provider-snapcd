data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}
data "snapcd_namespace_additional_trigger_path" "mytriggerpath" {
  path         = "shared/config"
  namespace_id = data.snapcd_namespace.mynamespace.id
}
