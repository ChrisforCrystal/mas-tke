import { BrowserRouter, Routes, Route, Link } from "react-router-dom";
import { LayoutDashboard, Server } from "lucide-react";
import Dashboard from "./pages/Dashboard";
import ClusterDetail from "./pages/ClusterDetail";

function App() {
  return (
    <BrowserRouter>
      <div className="min-h-screen bg-zinc-950 text-zinc-100 flex">
        {/* Sidebar */}
        <aside className="w-64 border-r border-zinc-800 p-4 flex flex-col">
          <div className="flex items-center gap-2 mb-8 px-2">
            <div className="w-8 h-8 bg-blue-600 rounded-lg flex items-center justify-center">
              <Server className="w-5 h-5 text-white" />
            </div>
            <h1 className="text-xl font-bold bg-gradient-to-r from-blue-400 to-indigo-400 bg-clip-text text-transparent">
              MAS-TKE
            </h1>
          </div>

          <nav className="space-y-1">
            <Link
              to="/"
              className="flex items-center gap-3 px-3 py-2 rounded-lg bg-zinc-900 text-blue-400"
            >
              <LayoutDashboard size={18} />
              <span>Clusters</span>
            </Link>
          </nav>
        </aside>

        {/* Main Content */}
        <main className="flex-1 overflow-auto">
          <Routes>
            <Route path="/" element={<Dashboard />} />
            <Route path="/clusters/:name" element={<ClusterDetail />} />
          </Routes>
        </main>
      </div>
    </BrowserRouter>
  );
}

export default App;
