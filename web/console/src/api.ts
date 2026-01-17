import axios from "axios";

// Development: Proxy handled by Vite (to localhost:8080)
// Production: Relative path (served by same origin)
const API_BASE = "/api";

export interface Cluster {
  name: string;
  status: "Healthy" | "Unhealthy" | "Unknown";
}

export const api = {
  listClusters: async () => {
    const res = await axios.get<Cluster[]>(`${API_BASE}/clusters`);
    return res.data;
  },

  createCluster: async (name: string) => {
    const res = await axios.post(`${API_BASE}/clusters`, {
      name,
      provider: "kind",
    });
    return res.data;
  },

  deleteCluster: async (name: string) => {
    const res = await axios.delete(`${API_BASE}/clusters/${name}`);
    return res.data;
  },

  // generic get
  listResources: async (clusterName: string, path: string) => {
    const res = await axios.get(`${API_BASE}/k8s/${clusterName}${path}`);
    return res.data;
  },

  // generic delete
  deleteResource: async (clusterName: string, url: string) => {
    const res = await axios.delete(`${API_BASE}/k8s/${clusterName}${url}`);
    return res.data;
  },

  // Specific helpers
  getPods: async (clusterName: string) =>
    api.listResources(clusterName, "/api/v1/pods"),
  getNodes: async (clusterName: string) =>
    api.listResources(clusterName, "/api/v1/nodes"),
  getDeployments: async (clusterName: string) =>
    api.listResources(clusterName, "/apis/apps/v1/deployments"),
  getServices: async (clusterName: string) =>
    api.listResources(clusterName, "/api/v1/services"),
  getNamespaces: async (clusterName: string) =>
    api.listResources(clusterName, "/api/v1/namespaces"),
};
