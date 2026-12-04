// A Namespace at the top level, by name.
data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}

// A Namespace inside another, by name.
data "snapcd_namespace" "payments" {
  name                = "payments"
  parent_namespace_id = data.snapcd_namespace.mynamespace.id
}

// Any Namespace, by the number shown beside its name in the dashboard.
data "snapcd_namespace" "by_number" {
  number = 42
}
