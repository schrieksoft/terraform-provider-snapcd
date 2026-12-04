resource "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}

resource "snapcd_namespace_terraform_remote_policy" "mypolicy" {
  name         = "mypolicy"
  namespace_id = snapcd_namespace.mynamespace.id

  repo_url = "https://github.com/myorg/policy-repo.git"
  revision = "v1.0.0"
  path     = "policies/terraform"
}
