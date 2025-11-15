import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { listClusters, listNodePools, listDeployments, listPods, getCurrentCluster } from '../services/api';

function Dashboard() {
  const [stats, setStats] = useState({
    clusters: 0,
    nodePools: 0,
    deployments: 0,
    pods: 0,
    loading: true,
  });
  const [currentCluster, setCurrentCluster] = useState(null);

  useEffect(() => {
    const fetchStats = async () => {
      try {
        const [clustersRes, nodePoolsRes, deploymentsRes, podsRes, currentClusterRes] = await Promise.all([
          listClusters(),
          listNodePools(),
          listDeployments(),
          listPods(),
          getCurrentCluster().catch(() => ({ data: { data: null } })), // Ignore errors for current cluster
        ]);

        // Handle both possible response structures
        const clustersData = clustersRes.data?.data || clustersRes.data || [];
        const nodePoolsData = nodePoolsRes.data?.data || nodePoolsRes.data || [];
        const deploymentsData = deploymentsRes.data?.data || deploymentsRes.data || [];
        const podsData = podsRes.data?.data || podsRes.data || [];
        const currentClusterData = currentClusterRes.data?.data || currentClusterRes.data || null;

        setStats({
          clusters: Array.isArray(clustersData) ? clustersData.length : 0,
          nodePools: Array.isArray(nodePoolsData) ? nodePoolsData.length : 0,
          deployments: Array.isArray(deploymentsData) ? deploymentsData.length : 0,
          pods: Array.isArray(podsData) ? podsData.length : 0,
          loading: false,
        });
        setCurrentCluster(currentClusterData);
      } catch (error) {
        console.error('Failed to fetch stats:', error);
        setStats({ ...stats, loading: false });
      }
    };

    fetchStats();
  }, []);

  if (stats.loading) {
    return (
      <div className="flex justify-center items-center h-64">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="px-4 py-6 sm:px-0">
      <div className="mb-8">
        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-3xl font-bold text-gray-900">Dashboard</h1>
            <p className="mt-2 text-sm text-gray-600">
              Overview of your KWOK Simulator resources
            </p>
          </div>
          {currentCluster && (
            <div className="bg-blue-50 border border-blue-200 rounded-lg px-4 py-2">
              <p className="text-xs text-blue-600 font-medium">Current Cluster</p>
              <p className="text-sm text-blue-900 font-semibold">{currentCluster.name}</p>
            </div>
          )}
        </div>
      </div>

      <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
        <Link
          to="/clusters"
          className="bg-white overflow-hidden shadow rounded-lg hover:shadow-lg transition-shadow"
        >
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-8 h-8 bg-blue-500 rounded-md flex items-center justify-center">
                  <svg
                    className="w-5 h-5 text-white"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth={2}
                      d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"
                    />
                  </svg>
                </div>
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">
                    Clusters
                  </dt>
                  <dd className="text-lg font-semibold text-gray-900">
                    {stats.clusters}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </Link>

        <Link
          to="/nodepools"
          className="bg-white overflow-hidden shadow rounded-lg hover:shadow-lg transition-shadow"
        >
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-8 h-8 bg-green-500 rounded-md flex items-center justify-center">
                  <svg
                    className="w-5 h-5 text-white"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth={2}
                      d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z"
                    />
                  </svg>
                </div>
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">
                    Node Pools
                  </dt>
                  <dd className="text-lg font-semibold text-gray-900">
                    {stats.nodePools}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </Link>

        <Link
          to="/deployments"
          className="bg-white overflow-hidden shadow rounded-lg hover:shadow-lg transition-shadow"
        >
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-8 h-8 bg-purple-500 rounded-md flex items-center justify-center">
                  <svg
                    className="w-5 h-5 text-white"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth={2}
                      d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"
                    />
                  </svg>
                </div>
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">
                    Deployments
                  </dt>
                  <dd className="text-lg font-semibold text-gray-900">
                    {stats.deployments}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </Link>

        <Link
          to="/pods"
          className="bg-white overflow-hidden shadow rounded-lg hover:shadow-lg transition-shadow"
        >
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-8 h-8 bg-orange-500 rounded-md flex items-center justify-center">
                  <svg
                    className="w-5 h-5 text-white"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeWidth={2}
                      d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4"
                    />
                  </svg>
                </div>
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">
                    Pods
                  </dt>
                  <dd className="text-lg font-semibold text-gray-900">
                    {stats.pods}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </Link>
      </div>
    </div>
  );
}

export default Dashboard;

