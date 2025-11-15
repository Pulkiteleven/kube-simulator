import { useState, useEffect } from 'react';
import {
  createSimulation,
  listSimulations,
  startSimulation,
  listClusters,
  listNodePools,
} from '../services/api';
import { format } from 'date-fns';

function Simulations() {
  const [simulations, setSimulations] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showStartModal, setShowStartModal] = useState(false);
  const [selectedSimulation, setSelectedSimulation] = useState(null);
  const [clusters, setClusters] = useState([]);
  const [availableNodePools, setAvailableNodePools] = useState([]);
  const [loadingOptions, setLoadingOptions] = useState(false);
  const [formData, setFormData] = useState({
    start_date: '',
    end_date: '',
    node_taint: '',
    local_node_pool: '',
    local_cluster_name: '',
    cluster: '',
  });
  const [startFormData, setStartFormData] = useState({
    simulation_id: '',
    resource_overrides: {},
  });
  const [overrideKey, setOverrideKey] = useState('');
  const [overrideValue, setOverrideValue] = useState({
    limits: { cpu: '', memory: '' },
    requests: { cpu: '', memory: '' },
  });
  const [error, setError] = useState(null);
  const [success, setSuccess] = useState(null);
  const [startingSimulation, setStartingSimulation] = useState(false);
  const [apiResponse, setApiResponse] = useState(null);

  useEffect(() => {
    fetchSimulations();
  }, []);

  const fetchClustersAndNodePools = async () => {
    try {
      setLoadingOptions(true);
      const [clustersRes, nodePoolsRes] = await Promise.all([
        listClusters(),
        listNodePools(),
      ]);

      const clustersData = clustersRes.data?.data || clustersRes.data || [];
      const nodePoolsData = nodePoolsRes.data?.data || nodePoolsRes.data || [];

      setClusters(Array.isArray(clustersData) ? clustersData : []);
      setAvailableNodePools(Array.isArray(nodePoolsData) ? nodePoolsData : []);
    } catch (err) {
      console.error('Error fetching clusters and node pools:', err);
    } finally {
      setLoadingOptions(false);
    }
  };

  const handleOpenCreateModal = () => {
    setShowCreateModal(true);
    fetchClustersAndNodePools();
  };

  const fetchSimulations = async () => {
    try {
      setLoading(true);
      const response = await listSimulations();
      console.log('Simulations API Response:', response);
      console.log('Response data:', response.data);
      console.log('Simulations data:', response.data?.data);
      
      // Handle both possible response structures
      const simulationsData = response.data?.data || response.data || [];
      setSimulations(Array.isArray(simulationsData) ? simulationsData : []);
      setError(null);
    } catch (err) {
      console.error('Error fetching simulations:', err);
      console.error('Error response:', err.response);
      setError(err.response?.data?.error || err.message || 'Failed to fetch simulations');
    } finally {
      setLoading(false);
    }
  };

  const handleCreate = async (e) => {
    e.preventDefault();
    try {
      setError(null);
      setSuccess(null);

      // Format dates to RFC3339 (datetime-local returns YYYY-MM-DDTHH:mm)
      // We need to add timezone offset or convert to UTC
      const startDate = formData.start_date
        ? new Date(formData.start_date).toISOString()
        : '';
      const endDate = formData.end_date
        ? new Date(formData.end_date).toISOString()
        : '';

      // Ensure local_cluster_name has 'kwok-' prefix (only for local cluster, not global)
      const localClusterName = formData.local_cluster_name.startsWith('kwok-')
        ? formData.local_cluster_name
        : `kwok-${formData.local_cluster_name}`;

      await createSimulation({
        ...formData,
        start_date: startDate,
        end_date: endDate,
        local_cluster_name: localClusterName,
        // cluster field (global/remote) should remain as-is without kwok- prefix
      });

      setSuccess('Simulation created successfully');
      setShowCreateModal(false);
      setFormData({
        start_date: '',
        end_date: '',
        node_taint: '',
        local_node_pool: '',
        local_cluster_name: '',
        cluster: '',
      });
      fetchSimulations();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to create simulation');
    }
  };

  const handleStart = async (e) => {
    e.preventDefault();
    try {
      setError(null);
      setSuccess(null);
      setApiResponse(null);
      setStartingSimulation(true);

      const response = await startSimulation({
        simulation_id: startFormData.simulation_id,
        resource_overrides: startFormData.resource_overrides,
      });

      setApiResponse(response.data);
      setSuccess('Simulation started successfully');
      
      // Don't close modal immediately - let user see the response
      // setShowStartModal(false);
      
      setStartFormData({
        simulation_id: '',
        resource_overrides: {},
      });
      setOverrideKey('');
      setOverrideValue({
        limits: { cpu: '', memory: '' },
        requests: { cpu: '', memory: '' },
      });
      fetchSimulations();
    } catch (err) {
      setError(err.response?.data?.error || err.message || 'Failed to start simulation');
      setApiResponse(err.response?.data || { error: err.message });
    } finally {
      setStartingSimulation(false);
    }
  };

  const addOverride = () => {
    if (!overrideKey) return;

    setStartFormData({
      ...startFormData,
      resource_overrides: {
        ...startFormData.resource_overrides,
        [overrideKey]: {
          limits: {
            cpu: overrideValue.limits.cpu,
            memory: overrideValue.limits.memory,
          },
          requests: {
            cpu: overrideValue.requests.cpu,
            memory: overrideValue.requests.memory,
          },
        },
      },
    });

    setOverrideKey('');
    setOverrideValue({
      limits: { cpu: '', memory: '' },
      requests: { cpu: '', memory: '' },
    });
  };

  const removeOverride = (key) => {
    const newOverrides = { ...startFormData.resource_overrides };
    delete newOverrides[key];
    setStartFormData({
      ...startFormData,
      resource_overrides: newOverrides,
    });
  };

  const openStartModal = (simulation) => {
    setSelectedSimulation(simulation);
    setStartFormData({
      simulation_id: simulation.simulationId || simulation.id,
      resource_overrides: {},
    });
    setApiResponse(null);
    setError(null);
    setSuccess(null);
    setStartingSimulation(false);
    setShowStartModal(true);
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
          <h1 className="text-3xl font-bold text-gray-900">Simulations</h1>
          <p className="mt-2 text-sm text-gray-600">
            Manage and run your simulations
          </p>
        </div>
        <button
          onClick={handleOpenCreateModal}
          className="bg-blue-600 hover:bg-blue-700 text-white font-medium py-2 px-4 rounded-md"
        >
          Create Simulation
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
          {simulations.length === 0 ? (
            <li className="px-6 py-4 text-center text-gray-500">
              No simulations found. Create your first simulation to get started.
            </li>
          ) : (
            simulations.map((simulation) => (
              <li key={simulation.id || simulation.simulationId} className="px-6 py-4">
                <div className="flex items-center justify-between">
                  <div className="flex-1">
                    <div className="flex items-center">
                      <h3 className="text-lg font-medium text-gray-900">
                        Simulation {simulation.simulationId || simulation.id}
                      </h3>
                    </div>
                    <div className="mt-2 text-sm text-gray-500">
                      {simulation.startTime && (
                        <p>
                          Start:{' '}
                          {format(
                            new Date(simulation.startTime),
                            'MMM dd, yyyy HH:mm'
                          )}
                        </p>
                      )}
                      {simulation.endTime && (
                        <p>
                          End:{' '}
                          {format(
                            new Date(simulation.endTime),
                            'MMM dd, yyyy HH:mm'
                          )}
                        </p>
                      )}
                      {simulation.clusterName && (
                        <p>Cluster: {simulation.clusterName}</p>
                      )}
                      {simulation.localClusterName && (
                        <p>Local Cluster: {simulation.localClusterName}</p>
                      )}
                      {simulation.localNodePool && (
                        <p>Node Pool: {simulation.localNodePool}</p>
                      )}
                      {simulation.nodePoolId && (
                        <p>Node Pool ID: {simulation.nodePoolId}</p>
                      )}
                    </div>
                  </div>
                  <button
                    onClick={() => openStartModal(simulation)}
                    className="ml-4 bg-green-600 hover:bg-green-700 text-white font-medium py-2 px-4 rounded-md"
                  >
                    Start
                  </button>
                </div>
              </li>
            ))
          )}
        </ul>
      </div>

      {/* Create Simulation Modal */}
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
                    Create New Simulation
                  </h3>
                  <div className="space-y-4">
                    <div className="grid grid-cols-2 gap-4">
                      <div>
                        <label
                          htmlFor="start_date"
                          className="block text-sm font-medium text-gray-700"
                        >
                          Start Date *
                        </label>
                        <input
                          type="datetime-local"
                          id="start_date"
                          required
                          value={formData.start_date}
                          onChange={(e) =>
                            setFormData({
                              ...formData,
                              start_date: e.target.value,
                            })
                          }
                          className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                        />
                      </div>
                      <div>
                        <label
                          htmlFor="end_date"
                          className="block text-sm font-medium text-gray-700"
                        >
                          End Date *
                        </label>
                        <input
                          type="datetime-local"
                          id="end_date"
                          required
                          value={formData.end_date}
                          onChange={(e) =>
                            setFormData({
                              ...formData,
                              end_date: e.target.value,
                            })
                          }
                          className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                        />
                      </div>
                    </div>

                    <div>
                      <label
                        htmlFor="node_taint"
                        className="block text-sm font-medium text-gray-700"
                      >
                        Node Taint *
                      </label>
                      <input
                        type="text"
                        id="node_taint"
                        required
                        value={formData.node_taint}
                        onChange={(e) =>
                          setFormData({
                            ...formData,
                            node_taint: e.target.value,
                          })
                        }
                        placeholder="key=value:effect"
                        className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                      />
                    </div>

                    <div>
                      <label
                        htmlFor="local_node_pool"
                        className="block text-sm font-medium text-gray-700"
                      >
                        Local Node Pool *
                      </label>
                      {loadingOptions ? (
                        <div className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 bg-gray-100 text-gray-500">
                          Loading node pools...
                        </div>
                      ) : (
                        <select
                          id="local_node_pool"
                          required
                          value={formData.local_node_pool}
                          onChange={(e) =>
                            setFormData({
                              ...formData,
                              local_node_pool: e.target.value,
                            })
                          }
                          className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                        >
                          <option value="">Select a node pool</option>
                          {availableNodePools.map((pool) => (
                            <option key={pool.id} value={pool.id}>
                              {pool.name} (ID: {pool.id})
                            </option>
                          ))}
                        </select>
                      )}
                    </div>

                    <div>
                      <label
                        htmlFor="local_cluster_name"
                        className="block text-sm font-medium text-gray-700"
                      >
                        Local Cluster Name *
                      </label>
                      {loadingOptions ? (
                        <div className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 bg-gray-100 text-gray-500">
                          Loading clusters...
                        </div>
                      ) : (
                        <select
                          id="local_cluster_name"
                          required
                          value={formData.local_cluster_name}
                          onChange={(e) => {
                            const clusterName = e.target.value;
                            // Prefix with 'kwok-' if not already prefixed
                            const contextName = clusterName.startsWith('kwok-') 
                              ? clusterName 
                              : `kwok-${clusterName}`;
                            setFormData({
                              ...formData,
                              local_cluster_name: contextName,
                            });
                          }}
                          className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                        >
                          <option value="">Select a cluster</option>
                          {clusters.map((cluster) => (
                            <option key={cluster.id} value={cluster.name}>
                              {cluster.name} (Context: kwok-{cluster.name})
                            </option>
                          ))}
                        </select>
                      )}
                    </div>

                    <div>
                      <label
                        htmlFor="cluster"
                        className="block text-sm font-medium text-gray-700"
                      >
                        Cluster (Global/Remote) *
                      </label>
                      <input
                        type="text"
                        id="cluster"
                        required
                        value={formData.cluster}
                        onChange={(e) =>
                          setFormData({
                            ...formData,
                            cluster: e.target.value,
                          })
                        }
                        placeholder="Enter cluster identifier"
                        className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                      />
                      <p className="mt-1 text-sm text-gray-500">
                        Enter the global/remote cluster identifier (not a local cluster)
                      </p>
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

      {/* Start Simulation Modal */}
      {showStartModal && (
        <div className="fixed z-10 inset-0 overflow-y-auto">
          <div className="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
            <div
              className="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
              onClick={() => {
                if (!startingSimulation) {
                  setShowStartModal(false);
                  setApiResponse(null);
                }
              }}
            ></div>

            <div className="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-3xl sm:w-full">
              <form onSubmit={handleStart}>
                <div className="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
                  <h3 className="text-lg leading-6 font-medium text-gray-900 mb-4">
                    Start Simulation with Resource Overrides
                  </h3>
                  
                  {/* Progress Bar */}
                  {startingSimulation && (
                    <div className="mb-4">
                      <div className="flex items-center justify-between mb-2">
                        <span className="text-sm font-medium text-gray-700">
                          Starting simulation...
                        </span>
                        <span className="text-sm text-gray-500">API call in progress</span>
                      </div>
                      <div className="w-full bg-gray-200 rounded-full h-2.5">
                        <div className="bg-blue-600 h-2.5 rounded-full animate-pulse" style={{ width: '100%' }}></div>
                      </div>
                    </div>
                  )}

                  {/* API Response Display */}
                  {apiResponse && !startingSimulation && (
                    <div className="mb-4 bg-gray-50 border border-gray-200 rounded-lg p-4">
                      <h4 className="text-sm font-semibold text-gray-900 mb-2">
                        API Response:
                      </h4>
                      <pre className="text-xs text-gray-700 overflow-x-auto bg-white p-3 rounded border border-gray-200 max-h-64 overflow-y-auto">
                        {JSON.stringify(apiResponse, null, 2)}
                      </pre>
                    </div>
                  )}
                  <div className="space-y-4">
                    <div>
                      <label className="block text-sm font-medium text-gray-700">
                        Simulation ID
                      </label>
                      <input
                        type="text"
                        value={startFormData.simulation_id}
                        disabled
                        className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 bg-gray-100 text-gray-500"
                      />
                    </div>

                    <div className="border-t pt-4">
                      <h4 className="text-md font-medium text-gray-900 mb-3">
                        Resource Overrides
                      </h4>

                      <div className="space-y-3 mb-4">
                        {Object.keys(startFormData.resource_overrides).map(
                          (key) => (
                            <div
                              key={key}
                              className="flex items-center justify-between bg-gray-50 p-3 rounded"
                            >
                              <div>
                                <span className="font-medium">{key}</span>
                                <div className="text-sm text-gray-600 mt-1">
                                  Limits: CPU={startFormData.resource_overrides[key].limits.cpu}, Memory={startFormData.resource_overrides[key].limits.memory}
                                  <br />
                                  Requests: CPU={startFormData.resource_overrides[key].requests.cpu}, Memory={startFormData.resource_overrides[key].requests.memory}
                                </div>
                              </div>
                              <button
                                type="button"
                                onClick={() => removeOverride(key)}
                                className="text-red-600 hover:text-red-900"
                              >
                                Remove
                              </button>
                            </div>
                          )
                        )}
                      </div>

                      <div className="border rounded-lg p-4 bg-gray-50">
                        <div className="mb-3">
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            Override Key (e.g., namespace/deployment)
                          </label>
                          <input
                            type="text"
                            value={overrideKey}
                            onChange={(e) => setOverrideKey(e.target.value)}
                            placeholder="namespace/deployment-name"
                            className="block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                          />
                        </div>

                        <div className="grid grid-cols-2 gap-4 mb-3">
                          <div>
                            <label className="block text-sm font-medium text-gray-700 mb-2">
                              Limits CPU
                            </label>
                            <input
                              type="text"
                              value={overrideValue.limits.cpu}
                              onChange={(e) =>
                                setOverrideValue({
                                  ...overrideValue,
                                  limits: {
                                    ...overrideValue.limits,
                                    cpu: e.target.value,
                                  },
                                })
                              }
                              placeholder="1000m"
                              className="block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                            />
                          </div>
                          <div>
                            <label className="block text-sm font-medium text-gray-700 mb-2">
                              Limits Memory
                            </label>
                            <input
                              type="text"
                              value={overrideValue.limits.memory}
                              onChange={(e) =>
                                setOverrideValue({
                                  ...overrideValue,
                                  limits: {
                                    ...overrideValue.limits,
                                    memory: e.target.value,
                                  },
                                })
                              }
                              placeholder="1Gi"
                              className="block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                            />
                          </div>
                        </div>

                        <div className="grid grid-cols-2 gap-4 mb-3">
                          <div>
                            <label className="block text-sm font-medium text-gray-700 mb-2">
                              Requests CPU
                            </label>
                            <input
                              type="text"
                              value={overrideValue.requests.cpu}
                              onChange={(e) =>
                                setOverrideValue({
                                  ...overrideValue,
                                  requests: {
                                    ...overrideValue.requests,
                                    cpu: e.target.value,
                                  },
                                })
                              }
                              placeholder="500m"
                              className="block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                            />
                          </div>
                          <div>
                            <label className="block text-sm font-medium text-gray-700 mb-2">
                              Requests Memory
                            </label>
                            <input
                              type="text"
                              value={overrideValue.requests.memory}
                              onChange={(e) =>
                                setOverrideValue({
                                  ...overrideValue,
                                  requests: {
                                    ...overrideValue.requests,
                                    memory: e.target.value,
                                  },
                                })
                              }
                              placeholder="512Mi"
                              className="block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                            />
                          </div>
                        </div>

                        <button
                          type="button"
                          onClick={addOverride}
                          className="w-full bg-gray-600 hover:bg-gray-700 text-white font-medium py-2 px-4 rounded-md"
                        >
                          Add Override
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
                <div className="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
                  <button
                    type="submit"
                    disabled={startingSimulation}
                    className="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-green-600 text-base font-medium text-white hover:bg-green-700 focus:outline-none sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {startingSimulation ? 'Starting...' : 'Start Simulation'}
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      setShowStartModal(false);
                      setApiResponse(null);
                      setStartingSimulation(false);
                    }}
                    disabled={startingSimulation}
                    className="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {apiResponse ? 'Close' : 'Cancel'}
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

export default Simulations;

