data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}
data "snapcd_module" "mymodule" {
  name         = "mymodule"
  namespace_id = data.snapcd_namespace.mynamespace.id
}
