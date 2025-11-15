import { useState, useEffect } from 'react';
import {
  createPod,
  listPods,
  deletePod,
  getPendingPods,
  schedulePendingPods,
  listNodePools,
} from '../services/api';
import { format } from 'date-fns';

function Pods() {
  const [pods, setPods] = useState([]);
  const [pendingPods, setPendingPods] = useState([]);
  const [nodePools, setNodePools] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showScheduleModal, setShowScheduleModal] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    namespace: 'default',
    containers: [{ name: '', image: '', resources: { requests: { cpu: '100m', memory: '128Mi' }, limits: { cpu: '200m', memory: '256Mi' } } }],
    labels: {},
    yaml: '',
  });
  const [selectedNodePool, setSelectedNodePool] = useState('');
  const [error, setError] = useState(null);
  const [success, setSuccess] = useState(null);
  const [useYAML, setUseYAML] = useState(false);
  const [activeTab, setActiveTab] = useState('all'); // 'all' or 'pending'

  useEffect(() => {
    fetchPods();
    fetchNodePools();
  }, []);

  useEffect(() => {
    if (activeTab === 'pending') {
      fetchPendingPods();
    }
  }, [activeTab]);

  const fetchPods = async () => {
    try {
      setLoading(true);
      const response = await listPods();
      const podsData = response.data?.data || response.data || [];
      setPods(Array.isArray(podsData) ? podsData : []);
      setError(null);
    } catch (err) {
      console.error('Error fetching pods:', err);
      setError(err.response?.data?.error || err.message || 'Failed to fetch pods');
    } finally {
      setLoading(false);
    }
  };

  const fetchPendingPods = async () => {
    try {
      const response = await getPendingPods();
      const pendingData = response.data?.data || response.data || [];
      setPendingPods(Array.isArray(pendingData) ? pendingData : []);
    } catch (err) {
      console.error('Error fetching pending pods:', err);
    }
  };

  const fetchNodePools = async () => {
    try {
      const response = await listNodePools();
      const nodePoolsData = response.data?.data || response.data || [];
      setNodePools(Array.isArray(nodePoolsData) ? nodePoolsData : []);
    } catch (err) {
      console.error('Error fetching node pools:', err);
    }
  };

  const handleCreate = async (e) => {
    e.preventDefault();
    try {
      setError(null);
      setSuccess(null);

      const requestData = useYAML
        ? { ...formData, yaml: formData.yaml }
        : {
            name: formData.name,
            namespace: formData.namespace,
            containers: formData.containers,
            labels: formData.labels,
          };

      await createPod(requestData);
      setSuccess('Pod created successfully');
      setShowCreateModal(false);
      setFormData({
        name: '',
        namespace: 'default',
        containers: [{ name: '', image: '', resources: { requests: { cpu: '100m', memory: '128Mi' }, limits: { cpu: '200m', memory: '256Mi' } } }],
        labels: {},
        yaml: '',
      });
      fetchPods();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to create pod');
    }
  };

  const handleDelete = async (id) => {
    if (!window.confirm('Are you sure you want to delete this pod?')) {
      return;
    }
    try {
      await deletePod(id);
      setSuccess('Pod deleted successfully');
      fetchPods();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to delete pod');
    }
  };

  const handleSchedule = async () => {
    if (!selectedNodePool) {
      setError('Please select a node pool');
      return;
    }
    try {
      setError(null);
      await schedulePendingPods(selectedNodePool);
      setSuccess('Pending pods scheduling triggered successfully');
      setShowScheduleModal(false);
      fetchPendingPods();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to schedule pending pods');
    }
  };

  if (loading) {
    return (
      <div className="flex justify-center items-center h-64">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  const displayPods = activeTab === 'pending' ? pendingPods : pods;

  return (
    <div className="px-4 py-6 sm:px-0">
      <div className="mb-6 flex justify-between items-center">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Pods</h1>
          <p className="mt-2 text-sm text-gray-600">
            Manage your Kubernetes pods
          </p>
        </div>
        <div className="flex gap-2">
          <button
            onClick={() => setShowScheduleModal(true)}
            className="bg-green-600 hover:bg-green-700 text-white font-medium py-2 px-4 rounded-md"
          >
            Schedule Pending Pods
          </button>
          <button
            onClick={() => setShowCreateModal(true)}
            className="bg-blue-600 hover:bg-blue-700 text-white font-medium py-2 px-4 rounded-md"
          >
            Create Pod
          </button>
        </div>
      </div>

      <div className="mb-4">
        <div className="border-b border-gray-200">
          <nav className="-mb-px flex space-x-8">
            <button
              onClick={() => setActiveTab('all')}
              className={`${
                activeTab === 'all'
                  ? 'border-blue-500 text-blue-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              } whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm`}
            >
              All Pods
            </button>
            <button
              onClick={() => setActiveTab('pending')}
              className={`${
                activeTab === 'pending'
                  ? 'border-blue-500 text-blue-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              } whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm`}
            >
              Pending Pods ({pendingPods.length})
            </button>
          </nav>
        </div>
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
          {displayPods.length === 0 ? (
            <li className="px-6 py-4 text-center text-gray-500">
              No {activeTab === 'pending' ? 'pending ' : ''}pods found.
            </li>
          ) : (
            displayPods.map((pod) => (
              <li key={pod.id || pod.metadata?.name} className="px-6 py-4">
                <div className="flex items-center justify-between">
                  <div className="flex-1">
                    <div className="flex items-center">
                      <h3 className="text-lg font-medium text-gray-900">
                        {pod.name || pod.metadata?.name}
                      </h3>
                      <span
                        className={`ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
                          (pod.status || pod.status?.phase) === 'Pending'
                            ? 'bg-yellow-100 text-yellow-800'
                            : (pod.status || pod.status?.phase) === 'Running'
                            ? 'bg-green-100 text-green-800'
                            : 'bg-gray-100 text-gray-800'
                        }`}
                      >
                        {pod.status || pod.status?.phase || 'Unknown'}
                      </span>
                    </div>
                    <div className="mt-2 text-sm text-gray-500">
                      <p>Namespace: {pod.namespace || pod.metadata?.namespace || 'default'}</p>
                      {pod.nodeId && <p>Node: {pod.nodeId}</p>}
                      {pod.createdAt && (
                        <p>
                          Created:{' '}
                          {format(new Date(pod.createdAt), 'MMM dd, yyyy HH:mm')}
                        </p>
                      )}
                    </div>
                  </div>
                  {activeTab === 'all' && (
                    <button
                      onClick={() => handleDelete(pod.id || pod.metadata?.name)}
                      className="ml-4 text-red-600 hover:text-red-900 font-medium"
                    >
                      Delete
                    </button>
                  )}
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

            <div className="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full">
              <form onSubmit={handleCreate}>
                <div className="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
                  <h3 className="text-lg leading-6 font-medium text-gray-900 mb-4">
                    Create New Pod
                  </h3>
                  <div className="space-y-4">
                    <div>
                      <label className="flex items-center">
                        <input
                          type="checkbox"
                          checked={useYAML}
                          onChange={(e) => setUseYAML(e.target.checked)}
                          className="mr-2"
                        />
                        <span className="text-sm text-gray-700">Use YAML</span>
                      </label>
                    </div>

                    {useYAML ? (
                      <div>
                        <label className="block text-sm font-medium text-gray-700">
                          YAML Content *
                        </label>
                        <textarea
                          required
                          rows="15"
                          value={formData.yaml}
                          onChange={(e) =>
                            setFormData({ ...formData, yaml: e.target.value })
                          }
                          className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500 font-mono text-sm"
                          placeholder="apiVersion: v1&#10;kind: Pod&#10;..."
                        />
                      </div>
                    ) : (
                      <>
                        <div className="grid grid-cols-2 gap-4">
                          <div>
                            <label className="block text-sm font-medium text-gray-700">
                              Name *
                            </label>
                            <input
                              type="text"
                              required
                              value={formData.name}
                              onChange={(e) =>
                                setFormData({ ...formData, name: e.target.value })
                              }
                              className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                            />
                          </div>
                          <div>
                            <label className="block text-sm font-medium text-gray-700">
                              Namespace *
                            </label>
                            <input
                              type="text"
                              required
                              value={formData.namespace}
                              onChange={(e) =>
                                setFormData({ ...formData, namespace: e.target.value })
                              }
                              className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                            />
                          </div>
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            Containers *
                          </label>
                          {formData.containers.map((container, idx) => (
                            <div key={idx} className="mb-4 p-4 border border-gray-200 rounded">
                              <div className="grid grid-cols-2 gap-4 mb-2">
                                <input
                                  type="text"
                                  placeholder="Container name"
                                  required
                                  value={container.name}
                                  onChange={(e) => {
                                    const newContainers = [...formData.containers];
                                    newContainers[idx].name = e.target.value;
                                    setFormData({ ...formData, containers: newContainers });
                                  }}
                                  className="block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3"
                                />
                                <input
                                  type="text"
                                  placeholder="Image"
                                  required
                                  value={container.image}
                                  onChange={(e) => {
                                    const newContainers = [...formData.containers];
                                    newContainers[idx].image = e.target.value;
                                    setFormData({ ...formData, containers: newContainers });
                                  }}
                                  className="block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3"
                                />
                              </div>
                              <div className="grid grid-cols-2 gap-4">
                                <div>
                                  <label className="block text-xs text-gray-600">CPU Request</label>
                                  <input
                                    type="text"
                                    value={container.resources.requests.cpu}
                                    onChange={(e) => {
                                      const newContainers = [...formData.containers];
                                      newContainers[idx].resources.requests.cpu = e.target.value;
                                      setFormData({ ...formData, containers: newContainers });
                                    }}
                                    className="block w-full border border-gray-300 rounded-md shadow-sm py-1 px-2 text-sm"
                                  />
                                </div>
                                <div>
                                  <label className="block text-xs text-gray-600">Memory Request</label>
                                  <input
                                    type="text"
                                    value={container.resources.requests.memory}
                                    onChange={(e) => {
                                      const newContainers = [...formData.containers];
                                      newContainers[idx].resources.requests.memory = e.target.value;
                                      setFormData({ ...formData, containers: newContainers });
                                    }}
                                    className="block w-full border border-gray-300 rounded-md shadow-sm py-1 px-2 text-sm"
                                  />
                                </div>
                              </div>
                            </div>
                          ))}
                          <button
                            type="button"
                            onClick={() =>
                              setFormData({
                                ...formData,
                                containers: [
                                  ...formData.containers,
                                  { name: '', image: '', resources: { requests: { cpu: '100m', memory: '128Mi' }, limits: { cpu: '200m', memory: '256Mi' } } },
                                ],
                              })
                            }
                            className="text-sm text-blue-600 hover:text-blue-800"
                          >
                            + Add Container
                          </button>
                        </div>
                      </>
                    )}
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

      {showScheduleModal && (
        <div className="fixed z-10 inset-0 overflow-y-auto">
          <div className="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
            <div
              className="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
              onClick={() => setShowScheduleModal(false)}
            ></div>

            <div className="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
              <div className="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
                <h3 className="text-lg leading-6 font-medium text-gray-900 mb-4">
                  Schedule Pending Pods
                </h3>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Select Node Pool *
                  </label>
                  <select
                    required
                    value={selectedNodePool}
                    onChange={(e) => setSelectedNodePool(e.target.value)}
                    className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                  >
                    <option value="">Select a node pool</option>
                    {nodePools.map((pool) => (
                      <option key={pool.id} value={pool.id}>
                        {pool.name}
                      </option>
                    ))}
                  </select>
                </div>
              </div>
              <div className="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
                <button
                  onClick={handleSchedule}
                  className="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-green-600 text-base font-medium text-white hover:bg-green-700 focus:outline-none sm:ml-3 sm:w-auto sm:text-sm"
                >
                  Schedule
                </button>
                <button
                  type="button"
                  onClick={() => setShowScheduleModal(false)}
                  className="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm"
                >
                  Cancel
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default Pods;

