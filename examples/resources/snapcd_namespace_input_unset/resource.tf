resource "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}



resource "snapcd_namespace_input_unset" "myparam" {
  input_kind   = "Param"
  name         = "myvar"
  namespace_id = snapcd_namespace.mynamespace.id
}
