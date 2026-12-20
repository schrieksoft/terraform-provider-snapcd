resource "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}

data "snapcd_runner" "myrunner" {
  name = "myrunner"
}

resource "snapcd_runner_namespace_supply" "myrunner_mynamespace" {
  runner_id    = data.snapcd_runner.myrunner.id
  namespace_id = snapcd_namespace.mynamespace.id

  // Also reaches the Modules in every Namespace below this one.
  inherited_by_descendants = true
}
