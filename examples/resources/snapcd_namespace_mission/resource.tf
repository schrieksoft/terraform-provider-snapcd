data "snapcd_agent" "myagent" {
  name = "myagent"
}

data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}

resource "snapcd_namespace_mission" "summarize_jobs" {
  agent_id     = data.snapcd_agent.myagent.id
  namespace_id = data.snapcd_namespace.mynamespace.id
  mission_type = "SummarizeJob"
}
