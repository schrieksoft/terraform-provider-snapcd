data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}
data "snapcd_namespace_input_from_definition" "myvar" {
  input_kind   = "Param"
  name         = "myvar"
  namespace_id = data.snapcd_namespace.mynamespace.id
}
