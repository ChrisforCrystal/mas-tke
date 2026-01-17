import { useEffect, useState } from "react";
import { api, type Cluster } from "../api";
import { Plus, Server, Activity, RefreshCw, Trash2 } from "lucide-react";
import { useNavigate } from "react-router-dom";

export default function Dashboard() {
  const [clusters, setClusters] = useState<Cluster[]>([]);
  const [isCreating, setIsCreating] = useState(false);
  const [newClusterName, setNewClusterName] = useState("");
  const navigate = useNavigate();

  const loadClusters = () => {
    api.listClusters().then(setClusters).catch(console.error);
  };

  useEffect(() => {
    loadClusters();
    const interval = setInterval(loadClusters, 5000);
    return () => clearInterval(interval);
  }, []);

  const handleCreate = async () => {
    if (!newClusterName) return;
    setIsCreating(true);
    try {
      await api.createCluster(newClusterName);
      setNewClusterName("");
      loadClusters();
    } catch (e) {
      alert("Failed to create cluster");
    } finally {
      setIsCreating(false);
    }
  };

  return (
    <div className="p-8 max-w-7xl mx-auto">
      <div className="flex items-center justify-between mb-8">
        <div>
          <h2 className="text-2xl font-bold text-white">Cluster Management</h2>
          <p className="text-zinc-400">
            Overview of all registered Kubernetes clusters
          </p>
        </div>
        <button
          onClick={loadClusters}
          className="p-2 hover:bg-zinc-800 rounded-full transition-colors"
        >
          <RefreshCw size={20} className="text-zinc-400" />
        </button>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {/* Create Card */}
        <div className="bg-zinc-900/50 border border-zinc-800 border-dashed rounded-xl p-6 flex flex-col items-center justify-center gap-4 hover:bg-zinc-900 transition-colors">
          <h3 className="text-lg font-medium text-zinc-300">
            New Kind Cluster
          </h3>
          <input
            type="text"
            placeholder="Cluster Name (e.g. dev-1)"
            className="bg-zinc-950 border border-zinc-800 rounded px-3 py-2 w-full text-sm focus:border-blue-500 outline-none"
            value={newClusterName}
            onChange={(e) => setNewClusterName(e.target.value)}
          />
          <button
            onClick={handleCreate}
            disabled={isCreating || !newClusterName}
            className="flex items-center gap-2 bg-blue-600 hover:bg-blue-500 text-white px-4 py-2 rounded-lg font-medium disabled:opacity-50 w-full justify-center"
          >
            {isCreating ? (
              <Activity className="animate-spin" />
            ) : (
              <Plus size={18} />
            )}
            {isCreating ? "Provisioning..." : "Create Cluster"}
          </button>
        </div>

        {/* Existing Clusters */}
        {clusters.map((cluster) => (
          <div
            key={cluster.name}
            onClick={() => navigate(`/clusters/${cluster.name}`)}
            className="bg-zinc-900 border border-zinc-800 rounded-xl p-6 cursor-pointer hover:border-blue-500/50 transition-colors group relative overflow-hidden"
          >
            <div className="absolute top-0 right-0 p-6 opacity-0 group-hover:opacity-10 opacity-5 transition-opacity">
              <Server size={100} />
            </div>

            <div className="flex items-center justify-between mb-4">
              <div className="w-10 h-10 bg-zinc-800 rounded-lg flex items-center justify-center">
                <Server className="text-zinc-400" />
              </div>
              <div
                className={`px-2 py-1 rounded text-xs font-medium ${
                  cluster.status === "Healthy"
                    ? "bg-green-500/10 text-green-400"
                    : "bg-red-500/10 text-red-400"
                }`}
              >
                {cluster.status}
              </div>
            </div>

            <div className="flex items-center justify-between">
              <div>
                <h3 className="text-lg font-bold text-white mb-1">
                  {cluster.name}
                </h3>
                <p className="text-sm text-zinc-500">Provider: Kind</p>
              </div>
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  if (confirm(`Delete cluster ${cluster.name}?`)) {
                    api.deleteCluster(cluster.name).then(loadClusters);
                  }
                }}
                className="p-2 hover:bg-red-900/40 rounded-lg text-zinc-600 hover:text-red-400 transition-colors z-10"
              >
                <Trash2 size={16} />
              </button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
