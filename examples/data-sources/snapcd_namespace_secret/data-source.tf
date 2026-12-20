data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}

data "snapcd_namespace_secret" "mysecret" {
  name         = "my-secret"
  namespace_id = data.snapcd_namespace.mynamespace.id
}
