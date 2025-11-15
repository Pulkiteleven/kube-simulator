import { BrowserRouter as Router, Routes, Route, Link, useLocation } from 'react-router-dom';
import { useState, useEffect } from 'react';
import Clusters from './pages/Clusters';
import NodePools from './pages/NodePools';
import Deployments from './pages/Deployments';
import Pods from './pages/Pods';
import Nodes from './pages/Nodes';
import Dashboard from './pages/Dashboard';
import { getCurrentCluster } from './services/api';

function Navigation() {
  const location = useLocation();
  const [currentCluster, setCurrentCluster] = useState(null);

  useEffect(() => {
    fetchCurrentCluster();
    // Refresh cluster info every 30 seconds
    const interval = setInterval(fetchCurrentCluster, 30000);
    return () => clearInterval(interval);
  }, []);

  const fetchCurrentCluster = async () => {
    try {
      const response = await getCurrentCluster();
      const currentClusterData = response.data?.data || response.data || null;
      setCurrentCluster(currentClusterData);
    } catch (err) {
      // Ignore errors - current cluster might not be set
      setCurrentCluster(null);
    }
  };

  const isActive = (path) => location.pathname === path;

  return (
    <nav className="bg-white shadow-sm border-b">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex justify-between h-16">
          <div className="flex">
            <div className="flex-shrink-0 flex items-center">
              <h1 className="text-xl font-bold text-gray-900">KWOK Simulator</h1>
            </div>
            <div className="hidden sm:ml-6 sm:flex sm:space-x-8">
              <Link
                to="/"
                className={`inline-flex items-center px-1 pt-1 border-b-2 text-sm font-medium ${
                  isActive('/')
                    ? 'border-blue-500 text-gray-900'
                    : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
                }`}
              >
                Dashboard
              </Link>
              <Link
                to="/clusters"
                className={`inline-flex items-center px-1 pt-1 border-b-2 text-sm font-medium ${
                  isActive('/clusters')
                    ? 'border-blue-500 text-gray-900'
                    : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
                }`}
              >
                Clusters
              </Link>
              <Link
                to="/nodepools"
                className={`inline-flex items-center px-1 pt-1 border-b-2 text-sm font-medium ${
                  isActive('/nodepools')
                    ? 'border-blue-500 text-gray-900'
                    : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
                }`}
              >
                Node Pools
              </Link>
              <Link
                to="/nodes"
                className={`inline-flex items-center px-1 pt-1 border-b-2 text-sm font-medium ${
                  isActive('/nodes')
                    ? 'border-blue-500 text-gray-900'
                    : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
                }`}
              >
                Nodes
              </Link>
              <Link
                to="/deployments"
                className={`inline-flex items-center px-1 pt-1 border-b-2 text-sm font-medium ${
                  isActive('/deployments')
                    ? 'border-blue-500 text-gray-900'
                    : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
                }`}
              >
                Deployments
              </Link>
              <Link
                to="/pods"
                className={`inline-flex items-center px-1 pt-1 border-b-2 text-sm font-medium ${
                  isActive('/pods')
                    ? 'border-blue-500 text-gray-900'
                    : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
                }`}
              >
                Pods
              </Link>
            </div>
          </div>
          {currentCluster && (
            <div className="flex items-center">
              <div className="bg-blue-50 border border-blue-200 rounded-lg px-4 py-2">
                <p className="text-xs text-blue-600 font-medium">Active Cluster</p>
                <p className="text-sm text-blue-900 font-semibold">{currentCluster.name}</p>
              </div>
            </div>
          )}
        </div>
      </div>
    </nav>
  );
}

function App() {
  return (
    <Router>
      <div className="min-h-screen bg-gray-50">
        <Navigation />

        <main className="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
          <Routes>
            <Route path="/" element={<Dashboard />} />
            <Route path="/clusters" element={<Clusters />} />
            <Route path="/nodepools" element={<NodePools />} />
            <Route path="/nodes" element={<Nodes />} />
            <Route path="/deployments" element={<Deployments />} />
            <Route path="/pods" element={<Pods />} />
          </Routes>
        </main>
      </div>
    </Router>
  );
}

export default App;

