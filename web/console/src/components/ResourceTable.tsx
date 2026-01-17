import { ActivityIcon, CheckCircle, XCircle, Trash2 } from "lucide-react";

interface ResourceTableProps {
  kind: string;
  items: any[];
  onDelete: (item: any) => void;
}

export function ResourceTable({ kind, items, onDelete }: ResourceTableProps) {
  if (!items || items.length === 0) {
    return (
      <div className="p-8 text-center text-zinc-500">No resources found</div>
    );
  }

  const columns = getColumns(kind);

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left text-sm">
        <thead>
          <tr className="bg-zinc-950/50 text-zinc-400">
            {columns.map((col) => (
              <th key={col.key} className="px-4 py-3 font-medium">
                {col.title}
              </th>
            ))}
            <th className="px-4 py-3 font-medium text-right">Actions</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-zinc-800">
          {items.map((item) => (
            <tr
              key={item.metadata?.uid || Math.random()}
              className="hover:bg-zinc-800/50 transition-colors group"
            >
              {columns.map((col) => (
                <td key={col.key} className="px-4 py-3 text-zinc-300">
                  {col.render(item)}
                </td>
              ))}
              <td className="px-4 py-3 text-right">
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    if (confirm(`Delete ${item.metadata?.name}?`)) {
                      onDelete(item);
                    }
                  }}
                  className="p-1.5 hover:bg-red-900/30 text-zinc-600 hover:text-red-400 rounded transition-colors"
                  title="Delete Resource"
                >
                  <Trash2 size={16} />
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

// Column Definitions
function getColumns(kind: string) {
  const common = [
    {
      title: "Name",
      key: "name",
      render: (i: any) => (
        <span className="font-medium text-white">{i.metadata?.name}</span>
      ),
    },
    {
      title: "Namespace",
      key: "ns",
      render: (i: any) => i.metadata?.namespace || "-",
    },
    {
      title: "Age",
      key: "age",
      render: (i: any) => calculateAge(i.metadata?.creationTimestamp),
    },
  ];

  switch (kind) {
    case "Pod":
      return [
        ...common,
        {
          title: "Status",
          key: "status",
          render: (i: any) => <StatusBadge phase={i.status?.phase} />,
        },
        {
          title: "Node",
          key: "node",
          render: (i: any) => i.spec?.nodeName || "-",
        },
        { title: "IP", key: "ip", render: (i: any) => i.status?.podIP || "-" },
      ];
    case "Node":
      return [
        {
          title: "Name",
          key: "name",
          render: (i: any) => (
            <span className="font-medium text-white">{i.metadata?.name}</span>
          ),
        },
        {
          title: "Status",
          key: "status",
          render: (i: any) => {
            const ready =
              i.status?.conditions?.find((c: any) => c.type === "Ready")
                ?.status === "True";
            return ready ? (
              <span className="text-green-400">Ready</span>
            ) : (
              <span className="text-red-400">NotReady</span>
            );
          },
        },
        {
          title: "Roles",
          key: "roles",
          render: (i: any) =>
            Object.keys(i.metadata?.labels || {})
              .filter((k) => k.includes("node-role.kubernetes.io"))
              .map((k) => k.split("/")[1])
              .join(", ") || "<none>",
        },
        {
          title: "Version",
          key: "ver",
          render: (i: any) => i.status?.nodeInfo?.kubeletVersion,
        },
      ];
    case "Deployment":
      return [
        ...common,
        {
          title: "Ready",
          key: "ready",
          render: (i: any) =>
            `${i.status?.readyReplicas || 0}/${i.spec?.replicas || 0}`,
        },
        {
          title: "Image",
          key: "image",
          render: (i: any) => (
            <span
              className="truncate max-w-xs block"
              title={i.spec?.template?.spec?.containers[0]?.image}
            >
              {i.spec?.template?.spec?.containers[0]?.image}
            </span>
          ),
        },
      ];
    case "Service":
      return [
        ...common,
        { title: "Type", key: "type", render: (i: any) => i.spec?.type },
        {
          title: "ClusterIP",
          key: "ip",
          render: (i: any) => i.spec?.clusterIP,
        },
        {
          title: "Ports",
          key: "ports",
          render: (i: any) =>
            i.spec?.ports
              ?.map((p: any) => `${p.port}:${p.targetPort}/${p.protocol}`)
              .join(", "),
        },
      ];
    default:
      return [
        { title: "Name", key: "name", render: (i: any) => i.metadata?.name },
        { title: "Kind", key: "kind", render: (i: any) => i.kind || kind },
      ];
  }
}

function calculateAge(timestamp: string) {
  if (!timestamp) return "-";
  const age = Date.now() - new Date(timestamp).getTime();
  if (age < 60000) return `${Math.floor(age / 1000)}s`;
  if (age < 3600000) return `${Math.floor(age / 60000)}m`;
  if (age < 86400000) return `${Math.floor(age / 3600000)}h`;
  return `${Math.floor(age / 86400000)}d`;
}

function StatusBadge({ phase }: { phase: string }) {
  if (phase === "Running" || phase === "Succeeded") {
    return (
      <span className="inline-flex items-center gap-1.5 text-green-400">
        <CheckCircle size={14} />
        {phase}
      </span>
    );
  }
  if (phase === "Failed") {
    return (
      <span className="inline-flex items-center gap-1.5 text-red-400">
        <XCircle size={14} />
        {phase}
      </span>
    );
  }
  return (
    <span className="inline-flex items-center gap-1.5 text-yellow-400">
      <ActivityIcon size={14} />
      {phase}
    </span>
  );
}
