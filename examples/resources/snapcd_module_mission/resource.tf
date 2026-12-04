data "snapcd_agent" "myagent" {
  name = "myagent"
}

data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}

data "snapcd_module" "mymodule" {
  name         = "mymodule"
  namespace_id = data.snapcd_namespace.mynamespace.id
}

resource "snapcd_module_mission" "diagnose_failures" {
  agent_id     = data.snapcd_agent.myagent.id
  module_id    = data.snapcd_module.mymodule.id
  mission_type = "AutoDiagnose"
}
