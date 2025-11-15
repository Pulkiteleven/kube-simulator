import { useState, useEffect } from 'react';
import { createCluster, listClusters, deleteCluster, getCurrentCluster, switchCluster } from '../services/api';
import { format } from 'date-fns';

function Clusters() {
  const [clusters, setClusters] = useState([]);
  const [currentCluster, setCurrentCluster] = useState(null);
  const [loading, setLoading] = useState(true);
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    labels: {},
    annotations: {},
  });
  const [error, setError] = useState(null);
  const [success, setSuccess] = useState(null);

  useEffect(() => {
    fetchClusters();
    fetchCurrentCluster();
  }, []);

  const fetchClusters = async () => {
    try {
      setLoading(true);
      const response = await listClusters();
      
      // Handle both possible response structures
      const clustersData = response.data?.data || response.data || [];
      setClusters(Array.isArray(clustersData) ? clustersData : []);
      setError(null);
    } catch (err) {
      console.error('Error fetching clusters:', err);
      setError(err.response?.data?.error || err.message || 'Failed to fetch clusters');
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
      setCurrentCluster(null);
    }
  };

  const handleSwitchCluster = async (clusterName) => {
    try {
      setError(null);
      setSuccess(null);
      await switchCluster(clusterName);
      setSuccess(`Switched to cluster '${clusterName}' successfully`);
      fetchCurrentCluster();
      fetchClusters();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to switch cluster');
    }
  };

  const handleCreate = async (e) => {
    e.preventDefault();
    try {
      setError(null);
      setSuccess(null);
      await createCluster(formData);
      setSuccess('Cluster created successfully');
      setShowCreateModal(false);
      setFormData({ name: '', labels: {}, annotations: {} });
      fetchClusters();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to create cluster');
    }
  };

  const handleDelete = async (id) => {
    if (!window.confirm('Are you sure you want to delete this cluster?')) {
      return;
    }
    try {
      await deleteCluster(id);
      setSuccess('Cluster deleted successfully');
      fetchClusters();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to delete cluster');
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
          <h1 className="text-3xl font-bold text-gray-900">Clusters</h1>
          <p className="mt-2 text-sm text-gray-600">
            Manage your Kubernetes clusters
          </p>
          {currentCluster && (
            <p className="mt-1 text-sm text-blue-600 font-medium">
              Current Cluster: <span className="font-semibold">{currentCluster.name}</span>
            </p>
          )}
        </div>
        <button
          onClick={() => setShowCreateModal(true)}
          className="bg-blue-600 hover:bg-blue-700 text-white font-medium py-2 px-4 rounded-md"
        >
          Create Cluster
        </button>
      </div>

      {error && (
        <div className="mb-4 bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
          {error}
        </div>
      )}

      {success && (
        <div className="mb-4 bg-green-50 border border-green-200 text-green-700 px-4 py-3 rounded">
          {success}
        </div>
      )}

      <div className="bg-white shadow overflow-hidden sm:rounded-md">
        <ul className="divide-y divide-gray-200">
          {clusters.length === 0 ? (
            <li className="px-6 py-4 text-center text-gray-500">
              No clusters found. Create your first cluster to get started.
            </li>
          ) : (
            clusters.map((cluster) => (
              <li key={cluster.id} className="px-6 py-4">
                <div className="flex items-center justify-between">
                  <div className="flex-1">
                    <div className="flex items-center">
                      <h3 className="text-lg font-medium text-gray-900">
                        {cluster.name}
                      </h3>
                      <span className="ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
                        {cluster.status || 'Active'}
                      </span>
                      {currentCluster && currentCluster.name === cluster.name && (
                        <span className="ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                          Current
                        </span>
                      )}
                    </div>
                    <div className="mt-2 text-sm text-gray-500">
                      <p>ID: {cluster.id}</p>
                      <p>
                        Created:{' '}
                        {format(
                          new Date(cluster.createdAt),
                          'MMM dd, yyyy HH:mm'
                        )}
                      </p>
                      {cluster.labels && Object.keys(cluster.labels).length > 0 && (
                        <div className="mt-1">
                          <span className="font-medium">Labels: </span>
                          {Object.entries(cluster.labels).map(([key, value]) => (
                            <span
                              key={key}
                              className="inline-block bg-gray-100 rounded px-2 py-0.5 text-xs mr-1"
                            >
                              {key}={value}
                            </span>
                          ))}
                        </div>
                      )}
                    </div>
                  </div>
                  <div className="flex gap-2">
                    {(!currentCluster || currentCluster.name !== cluster.name) && (
                      <button
                        onClick={() => handleSwitchCluster(cluster.name)}
                        className="text-blue-600 hover:text-blue-900 font-medium"
                      >
                        Switch
                      </button>
                    )}
                    <button
                      onClick={() => handleDelete(cluster.id)}
                      className="text-red-600 hover:text-red-900 font-medium"
                    >
                      Delete
                    </button>
                  </div>
                </div>
              </li>
            ))
          )}
        </ul>
      </div>

      {showCreateModal && (
        <div className="fixed z-10 inset-0 overflow-y-auto">
          <div className="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
            <div
              className="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
              onClick={() => setShowCreateModal(false)}
            ></div>

            <div className="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
              <form onSubmit={handleCreate}>
                <div className="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
                  <h3 className="text-lg leading-6 font-medium text-gray-900 mb-4">
                    Create New Cluster
                  </h3>
                  <div className="space-y-4">
                    <div>
                      <label
                        htmlFor="name"
                        className="block text-sm font-medium text-gray-700"
                      >
                        Cluster Name *
                      </label>
                      <input
                        type="text"
                        id="name"
                        required
                        value={formData.name}
                        onChange={(e) =>
                          setFormData({ ...formData, name: e.target.value })
                        }
                        className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                      />
                    </div>
                  </div>
                </div>
                <div className="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
                  <button
                    type="submit"
                    className="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-blue-600 text-base font-medium text-white hover:bg-blue-700 focus:outline-none sm:ml-3 sm:w-auto sm:text-sm"
                  >
                    Create
                  </button>
                  <button
                    type="button"
                    onClick={() => setShowCreateModal(false)}
                    className="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm"
                  >
                    Cancel
                  </button>
                </div>
              </form>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default Clusters;

