import { useState, useEffect } from 'react';
import { listNodes, getCurrentCluster } from '../services/api';
import { format } from 'date-fns';

function Nodes() {
  const [nodes, setNodes] = useState([]);
  const [currentCluster, setCurrentCluster] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    fetchNodes();
    fetchCurrentCluster();
  }, []);

  const fetchNodes = async () => {
    try {
      setLoading(true);
      const response = await listNodes();
      console.log('Nodes API Response:', response);
      
      // Handle response structure
      const responseData = response.data?.data || response.data || {};
      const nodesData = responseData.nodes || responseData || [];
      const clusterData = responseData.cluster || null;
      
      setNodes(Array.isArray(nodesData) ? nodesData : []);
      if (clusterData) {
        setCurrentCluster(clusterData);
      }
      setError(null);
    } catch (err) {
      console.error('Error fetching nodes:', err);
      setError(err.response?.data?.error || err.message || 'Failed to fetch nodes');
    } finally {
      setLoading(false);
    }
  };

  const fetchCurrentCluster = async () => {
    try {
      const response = await getCurrentCluster();
      const currentClusterData = response.data?.data || response.data || null;
      setCurrentCluster(currentClusterData);
    } catch (err) {
      // Ignore errors - current cluster might not be set
      console.warn('Failed to get current cluster:', err);
    }
  };

  if (loading) {
    return (
      <div className="flex justify-center items-center h-64">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="px-4 py-6 sm:px-0">
      <div className="mb-6 flex justify-between items-center">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Nodes</h1>
          <p className="mt-2 text-sm text-gray-600">
            View nodes in the current cluster
          </p>
          {currentCluster && (
            <p className="mt-1 text-sm text-blue-600 font-medium">
              Current Cluster: <span className="font-semibold">{currentCluster.name}</span>
            </p>
          )}
        </div>
        <button
          onClick={fetchNodes}
          className="bg-blue-600 hover:bg-blue-700 text-white font-medium py-2 px-4 rounded-md"
        >
          Refresh
        </button>
      </div>

      {error && (
        <div className="mb-4 bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
          {error}
        </div>
      )}

      <div className="bg-white shadow overflow-hidden sm:rounded-md">
        <ul className="divide-y divide-gray-200">
          {nodes.length === 0 ? (
            <li className="px-6 py-4 text-center text-gray-500">
              No nodes found in the current cluster.
            </li>
          ) : (
            nodes.map((node) => (
              <li key={node.id || node.name} className="px-6 py-4">
                <div className="flex items-center justify-between">
                  <div className="flex-1">
                    <div className="flex items-center">
                      <h3 className="text-lg font-medium text-gray-900">
                        {node.name}
                      </h3>
                      <span
                        className={`ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
                          node.ready
                            ? 'bg-green-100 text-green-800'
                            : 'bg-red-100 text-red-800'
                        }`}
                      >
                        {node.status || (node.ready ? 'Ready' : 'NotReady')}
                      </span>
                      {node.unschedulable && (
                        <span className="ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800">
                          Unschedulable
                        </span>
                      )}
                    </div>
                    <div className="mt-2 text-sm text-gray-500">
                      <p>ID: {node.id || node.name}</p>
                      <div className="mt-2 grid grid-cols-2 gap-4">
                        <div>
                          <p className="font-medium text-gray-700">Capacity</p>
                          <p>CPU: {node.capacity?.cpu || 'N/A'}</p>
                          <p>Memory: {node.capacity?.memory || 'N/A'}</p>
                        </div>
                        <div>
                          <p className="font-medium text-gray-700">Allocatable</p>
                          <p>CPU: {node.allocatable?.cpu || 'N/A'}</p>
                          <p>Memory: {node.allocatable?.memory || 'N/A'}</p>
                        </div>
                      </div>
                      {node.createdAt && (
                        <p className="mt-2">
                          Created:{' '}
                          {format(new Date(node.createdAt), 'MMM dd, yyyy HH:mm')}
                        </p>
                      )}
                      {node.labels && Object.keys(node.labels).length > 0 && (
                        <div className="mt-2">
                          <p className="font-medium text-gray-700">Labels:</p>
                          <div className="flex flex-wrap gap-2 mt-1">
                            {Object.entries(node.labels).map(([key, value]) => (
                              <span
                                key={key}
                                className="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-800"
                              >
                                {key}={value}
                              </span>
                            ))}
                          </div>
                        </div>
                      )}
                    </div>
                  </div>
                </div>
              </li>
            ))
          )}
        </ul>
      </div>
    </div>
  );
}

export default Nodes;

