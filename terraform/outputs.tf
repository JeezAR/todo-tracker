output "cluster_name" {
  description = "Nombre del cluster de KinD aprovisionado"
  value       = kind_cluster.default.name
}

output "cluster_endpoint" {
  description = "Endpoint del API Server de Kubernetes"
  value       = kind_cluster.default.endpoint
}

output "namespace_created" {
  description = "Namespace creado para las aplicaciones"
  value       = kubernetes_namespace.apps.metadata[0].name
}