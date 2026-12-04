data "snapcd_namespace" "mynamespace" {
  name = "mynamespace"
}
data "snapcd_namespace_extra_file" "myextrafile" {
  file_name    = "myextrafile.tf"
  namespace_id = data.snapcd_namespace.mynamespace.id
}
