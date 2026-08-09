# Configuración del Provider de KinD
provider "kind" {}

# Definición del Cluster de Kubernetes local
resource "kind_cluster" "default" {
  name           = "platform-cluster"
  node_image     = "kindest/node:v1.29.2"
  wait_for_ready = true

  kind_config {
    kind        = "Cluster"
    api_version = "kind.x-k8s.io/v1alpha4"

    # Nodo Control Plane
    node {
      role = "control-plane"

      # Mapeo de puertos para el Ingress Controller (HTTP/HTTPS)
      extra_port_mappings {
        container_port = 80
        host_port      = 80
        protocol       = "TCP"
      }
      extra_port_mappings {
        container_port = 443
        host_port      = 443
        protocol       = "TCP"
      }
    }

    # Nodo Worker
    node {
      role = "worker"
    }
  }
}

# Configuración del Provider de Kubernetes (usa las credenciales del cluster recién creado)
provider "kubernetes" {
  host                   = kind_cluster.default.endpoint
  client_certificate     = kind_cluster.default.client_certificate
  client_key             = kind_cluster.default.client_key
  cluster_ca_certificate = kind_cluster.default.cluster_ca_certificate
}

# Creación de Namespaces para aislar entornos
resource "kubernetes_namespace" "apps" {
  metadata {
    name = "todo-apps"
    labels = {
      environment = "development"
      managed_by  = "terraform"
    }
  }

  depends_on = [kind_cluster.default]
}