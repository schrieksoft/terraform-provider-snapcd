data "snapcd_stack" "mystack" {
  name = "mystack"
}

resource "snapcd_namespace" "mynamespace" {
  name     = "mynamespace"
  stack_id = data.snapcd_stack.mystack.id
}



resource "snapcd_namespace_input_unset" "myparam" {
  input_kind   = "Param"
  name         = "myvar"
  namespace_id = snapcd_namespace.mynamespace.id
}
