data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}
data "snapcd_namespace_input_unset" "myvar" {
  input_kind   = "Param"
  name         = "myvar"
  namespace_id = data.snapcd_namespace.mynamespace.id
}
