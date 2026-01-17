import { useEffect, useState } from "react";
import { useParams, Link } from "react-router-dom";
import { api } from "../api";
import {
  ArrowLeft,
  AlertCircle,
  Box,
  Server,
  Layers,
  Network,
  FileText,
  Database,
} from "lucide-react";
import { ResourceTable } from "../components/ResourceTable";

type ResourceType =
  | "pods"
  | "nodes"
  | "deployments"
  | "services"
  | "namespaces";

export default function ClusterDetail() {
  const { name } = useParams<{ name: string }>();
  const [activeTab, setActiveTab] = useState<ResourceType>("pods");
  const [items, setItems] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const loadData = async () => {
    if (!name) return;
    setLoading(true);
    try {
      let data;
      switch (activeTab) {
        case "nodes":
          data = await api.getNodes(name);
          break;
        case "deployments":
          data = await api.getDeployments(name);
          break;
        case "services":
          data = await api.getServices(name);
          break;
        case "namespaces":
          data = await api.getNamespaces(name);
          break;
        default:
          data = await api.getPods(name);
      }
      setItems(data.items || []);
      setError("");
    } catch (e) {
      console.error(e);
      setError(`Failed to load ${activeTab}`);
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async (item: any) => {
    if (!name) return;
    try {
      const ns = item.metadata?.namespace;
      const resourceName = item.metadata?.name;
      let url = "";

      // Construct API URL for delete
      // This is a naive router, for production use a robust mapper or selfLink
      switch (activeTab) {
        case "pods":
          url = `/api/v1/namespaces/${ns}/pods/${resourceName}`;
          break;
        case "nodes":
          url = `/api/v1/nodes/${resourceName}`;
          break;
        case "deployments":
          url = `/apis/apps/v1/namespaces/${ns}/deployments/${resourceName}`;
          break;
        case "services":
          url = `/api/v1/namespaces/${ns}/services/${resourceName}`;
          break;
        case "namespaces":
          url = `/api/v1/namespaces/${resourceName}`;
          break;
      }

      if (url) {
        await api.deleteResource(name, url);
        loadData(); // Refresh
      }
    } catch (e) {
      alert("Failed to delete resource: " + e);
    }
  };

  useEffect(() => {
    loadData();
    // Poll every 5s
    const interval = setInterval(loadData, 5000);
    return () => clearInterval(interval);
  }, [name, activeTab]);

  if (!name) return null;

  const navItems = [
    { id: "nodes", label: "Nodes", icon: Server },
    { id: "namespaces", label: "Namespaces", icon: Database },
    { id: "pods", label: "Pods", icon: Box },
    { id: "deployments", label: "Deployments", icon: Layers },
    { id: "services", label: "Services", icon: Network },
  ];

  return (
    <div className="flex bg-zinc-950 min-h-screen">
      {/* Sidebar Nav (Cluster Context) */}
      <aside className="w-56 bg-zinc-900/50 border-r border-zinc-800 flex flex-col pt-6">
        <div className="px-6 mb-6">
          <Link
            to="/"
            className="inline-flex items-center gap-2 text-zinc-400 hover:text-white mb-4 transition-colors text-sm"
          >
            <ArrowLeft size={14} />
            Back
          </Link>
          <h1 className="text-xl font-bold text-white truncate" title={name}>
            {name}
          </h1>
          <div className="mt-2 px-2 py-0.5 inline-flex rounded-full bg-blue-500/10 text-blue-400 text-xs font-medium border border-blue-500/20">
            Active
          </div>
        </div>

        <nav className="flex-1 px-4 space-y-1">
          {navItems.map((item) => (
            <button
              key={item.id}
              onClick={() => setActiveTab(item.id as ResourceType)}
              className={`w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-colors ${
                activeTab === item.id
                  ? "bg-blue-600/10 text-blue-400"
                  : "text-zinc-400 hover:bg-zinc-800 hover:text-zinc-200"
              }`}
            >
              <item.icon size={18} />
              {item.label}
            </button>
          ))}
        </nav>
      </aside>

      {/* Main Content */}
      <div className="flex-1 p-8 overflow-auto">
        <div className="mb-6 flex items-center justify-between">
          <h2 className="text-2xl font-semibold text-white capitalize flex items-center gap-3">
            {/* Icon matching active tab */}
            {(() => {
              const Icon =
                navItems.find((i) => i.id === activeTab)?.icon || FileText;
              return <Icon size={24} className="text-zinc-500" />;
            })()}
            {activeTab}
          </h2>
          <div className="text-sm text-zinc-500">
            {loading
              ? "Refreshing..."
              : `Last updated: ${new Date().toLocaleTimeString()}`}
          </div>
        </div>

        {error && (
          <div className="bg-red-900/20 border border-red-900/50 text-red-400 p-4 rounded-lg mb-6 flex items-center gap-3">
            <AlertCircle size={20} />
            {error}
          </div>
        )}

        <div className="bg-zinc-900 border border-zinc-800 rounded-xl overflow-hidden shadow-sm">
          <ResourceTable
            kind={activeTab.charAt(0).toUpperCase() + activeTab.slice(1, -1)} // pods -> Pod
            items={items}
            onDelete={handleDelete}
          />
        </div>
      </div>
    </div>
  );
}
