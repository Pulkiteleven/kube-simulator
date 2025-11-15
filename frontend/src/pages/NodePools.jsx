import { useState, useEffect } from 'react';
import {
  createNodePool,
  createNodePoolFromForm,
  listNodePools,
  deleteNodePool,
  createNodeInPool,
} from '../services/api';
import { format } from 'date-fns';

function NodePools() {
  const [nodePools, setNodePools] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    nodeTaint: {
      key: '',
      value: '',
      effect: 'NoSchedule',
    },
    minNodeCount: 0,
    maxNodeCount: 10,
    nodeYaml: '',
    nodeTemplateFile: null,
  });
  const [useFormAPI, setUseFormAPI] = useState(false);
  const [error, setError] = useState(null);
  const [success, setSuccess] = useState(null);
  const [showCreateNodeModal, setShowCreateNodeModal] = useState(false);
  const [selectedNodePoolId, setSelectedNodePoolId] = useState('');
  const [nodeFormData, setNodeFormData] = useState({
    name: '',
  });

  useEffect(() => {
    fetchNodePools();
  }, []);

  const fetchNodePools = async () => {
    try {
      setLoading(true);
      const response = await listNodePools();
      console.log('Node Pools API Response:', response);
      console.log('Response data:', response.data);
      console.log('Node Pools data:', response.data?.data);
      
      // Handle both possible response structures
      const nodePoolsData = response.data?.data || response.data || [];
      setNodePools(Array.isArray(nodePoolsData) ? nodePoolsData : []);
      setError(null);
    } catch (err) {
      console.error('Error fetching node pools:', err);
      console.error('Error response:', err.response);
      setError(err.response?.data?.error || err.message || 'Failed to fetch node pools');
    } finally {
      setLoading(false);
    }
  };

  const handleCreate = async (e) => {
    e.preventDefault();
    try {
      setError(null);
      setSuccess(null);

      if (useFormAPI) {
        const formDataToSend = new FormData();
        formDataToSend.append('name', formData.name);
        formDataToSend.append('minNodeCount', formData.minNodeCount.toString());
        formDataToSend.append('maxNodeCount', formData.maxNodeCount.toString());

        if (formData.nodeTemplateFile) {
          formDataToSend.append('nodeTemplate', formData.nodeTemplateFile);
        } else if (formData.nodeYaml) {
          formDataToSend.append('nodeYaml', formData.nodeYaml);
        }

        await createNodePoolFromForm(formDataToSend);
      } else {
        await createNodePool({
          name: formData.name,
          nodeTaint: formData.nodeTaint,
          minNodeCount: formData.minNodeCount,
          maxNodeCount: formData.maxNodeCount,
        });
      }

      setSuccess('Node pool created successfully');
      setShowCreateModal(false);
      setFormData({
        name: '',
        nodeTaint: { key: '', value: '', effect: 'NoSchedule' },
        minNodeCount: 0,
        maxNodeCount: 10,
        nodeYaml: '',
        nodeTemplateFile: null,
      });
      fetchNodePools();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to create node pool');
    }
  };

  const handleDelete = async (id) => {
    if (!window.confirm('Are you sure you want to delete this node pool?')) {
      return;
    }
    try {
      await deleteNodePool(id);
      setSuccess('Node pool deleted successfully');
      fetchNodePools();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to delete node pool');
    }
  };

  const handleCreateNode = (nodePoolId) => {
    setSelectedNodePoolId(nodePoolId);
    setShowCreateNodeModal(true);
    setNodeFormData({
      name: '',
    });
  };

  const handleCreateNodeSubmit = async (e) => {
    if (e && e.preventDefault) {
      e.preventDefault();
    }
    try {
      setError(null);
      setSuccess(null);
      
      if (!selectedNodePoolId) {
        setError('No node pool selected');
        return;
      }
      
      console.log('=== Creating Node ===');
      console.log('Node Pool ID:', selectedNodePoolId);
      console.log('Form Data:', nodeFormData);
      
      // Always send an object, even if empty - backend will use node pool template
      const requestData = {
        name: nodeFormData.name || undefined, // Send undefined instead of empty string
      };
      
      console.log('Request Data being sent:', requestData);
      console.log('API Endpoint:', `/api/v1/nodepools/${selectedNodePoolId}/nodes`);
      
      const response = await createNodeInPool(selectedNodePoolId, requestData);
      console.log('Response received:', response);
      
      setSuccess('Node created successfully in node pool');
      setShowCreateNodeModal(false);
      setNodeFormData({ name: '' }); // Reset form
      fetchNodePools();
    } catch (err) {
      console.error('=== Error Creating Node ===');
      console.error('Full error object:', err);
      console.error('Error response:', err.response);
      console.error('Error response data:', err.response?.data);
      console.error('Error message:', err.message);
      console.error('Error stack:', err.stack);
      
      const errorMessage = err.response?.data?.error || 
                          err.response?.data?.message || 
                          err.message || 
                          'Failed to create node';
      setError(`Error: ${errorMessage}`);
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
          <h1 className="text-3xl font-bold text-gray-900">Node Pools</h1>
          <p className="mt-2 text-sm text-gray-600">
            Manage your node pool configurations
          </p>
        </div>
        <button
          onClick={() => setShowCreateModal(true)}
          className="bg-blue-600 hover:bg-blue-700 text-white font-medium py-2 px-4 rounded-md"
        >
          Create Node Pool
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
          {nodePools.length === 0 ? (
            <li className="px-6 py-4 text-center text-gray-500">
              No node pools found. Create your first node pool to get started.
            </li>
          ) : (
            nodePools.map((pool) => (
              <li key={pool.id} className="px-6 py-4">
                <div className="flex items-center justify-between">
                  <div className="flex-1">
                    <div className="flex items-center">
                      <h3 className="text-lg font-medium text-gray-900">
                        {pool.name}
                      </h3>
                    </div>
                    <div className="mt-2 text-sm text-gray-500">
                      <p>ID: {pool.id}</p>
                      <p>
                        Nodes: {pool.currentNodes || 0} (Min: {pool.minNodeCount}, Max:{' '}
                        {pool.maxNodeCount})
                      </p>
                      <p>
                        Created:{' '}
                        {format(
                          new Date(pool.createdAt),
                          'MMM dd, yyyy HH:mm'
                        )}
                      </p>
                    </div>
                  </div>
                  <div className="flex gap-2">
                    <button
                      onClick={() => handleCreateNode(pool.id)}
                      className="text-blue-600 hover:text-blue-900 font-medium"
                    >
                      Add Node
                    </button>
                    <button
                      onClick={() => handleDelete(pool.id)}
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

            <div className="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full">
              <form onSubmit={handleCreate}>
                <div className="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
                  <h3 className="text-lg leading-6 font-medium text-gray-900 mb-4">
                    Create New Node Pool
                  </h3>
                  <div className="space-y-4">
                    <div>
                      <label className="flex items-center">
                        <input
                          type="checkbox"
                          checked={useFormAPI}
                          onChange={(e) => setUseFormAPI(e.target.checked)}
                          className="mr-2"
                        />
                        <span className="text-sm text-gray-700">
                          Use Form API (with file upload)
                        </span>
                      </label>
                    </div>

                    <div>
                      <label
                        htmlFor="name"
                        className="block text-sm font-medium text-gray-700"
                      >
                        Node Pool Name *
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

                    {!useFormAPI && (
                      <div className="grid grid-cols-3 gap-4">
                        <div>
                          <label
                            htmlFor="taintKey"
                            className="block text-sm font-medium text-gray-700"
                          >
                            Taint Key *
                          </label>
                          <input
                            type="text"
                            id="taintKey"
                            required
                            value={formData.nodeTaint.key}
                            onChange={(e) =>
                              setFormData({
                                ...formData,
                                nodeTaint: {
                                  ...formData.nodeTaint,
                                  key: e.target.value,
                                },
                              })
                            }
                            className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                          />
                        </div>
                        <div>
                          <label
                            htmlFor="taintValue"
                            className="block text-sm font-medium text-gray-700"
                          >
                            Taint Value *
                          </label>
                          <input
                            type="text"
                            id="taintValue"
                            required
                            value={formData.nodeTaint.value}
                            onChange={(e) =>
                              setFormData({
                                ...formData,
                                nodeTaint: {
                                  ...formData.nodeTaint,
                                  value: e.target.value,
                                },
                              })
                            }
                            className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                          />
                        </div>
                        <div>
                          <label
                            htmlFor="taintEffect"
                            className="block text-sm font-medium text-gray-700"
                          >
                            Taint Effect *
                          </label>
                          <select
                            id="taintEffect"
                            required
                            value={formData.nodeTaint.effect}
                            onChange={(e) =>
                              setFormData({
                                ...formData,
                                nodeTaint: {
                                  ...formData.nodeTaint,
                                  effect: e.target.value,
                                },
                              })
                            }
                            className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                          >
                            <option value="NoSchedule">NoSchedule</option>
                            <option value="PreferNoSchedule">
                              PreferNoSchedule
                            </option>
                            <option value="NoExecute">NoExecute</option>
                          </select>
                        </div>
                      </div>
                    )}

                    <div className="grid grid-cols-2 gap-4">
                      <div>
                        <label
                          htmlFor="minNodeCount"
                          className="block text-sm font-medium text-gray-700"
                        >
                          Min Node Count
                        </label>
                        <input
                          type="number"
                          id="minNodeCount"
                          min="0"
                          value={formData.minNodeCount}
                          onChange={(e) =>
                            setFormData({
                              ...formData,
                              minNodeCount: parseInt(e.target.value) || 0,
                            })
                          }
                          className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                        />
                      </div>
                      <div>
                        <label
                          htmlFor="maxNodeCount"
                          className="block text-sm font-medium text-gray-700"
                        >
                          Max Node Count
                        </label>
                        <input
                          type="number"
                          id="maxNodeCount"
                          min="1"
                          value={formData.maxNodeCount}
                          onChange={(e) =>
                            setFormData({
                              ...formData,
                              maxNodeCount: parseInt(e.target.value) || 10,
                            })
                          }
                          className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                        />
                      </div>
                    </div>

                    {useFormAPI && (
                      <div>
                        <label
                          htmlFor="nodeTemplateFile"
                          className="block text-sm font-medium text-gray-700"
                        >
                          Node Template File (YAML)
                        </label>
                        <input
                          type="file"
                          id="nodeTemplateFile"
                          accept=".yaml,.yml"
                          onChange={(e) =>
                            setFormData({
                              ...formData,
                              nodeTemplateFile: e.target.files[0],
                            })
                          }
                          className="mt-1 block w-full text-sm text-gray-500 file:mr-4 file:py-2 file:px-4 file:rounded-md file:border-0 file:text-sm file:font-semibold file:bg-blue-50 file:text-blue-700 hover:file:bg-blue-100"
                        />
                        <div className="mt-2">
                          <label
                            htmlFor="nodeYaml"
                            className="block text-sm font-medium text-gray-700"
                          >
                            Or paste YAML content
                          </label>
                          <textarea
                            id="nodeYaml"
                            rows="6"
                            value={formData.nodeYaml}
                            onChange={(e) =>
                              setFormData({
                                ...formData,
                                nodeYaml: e.target.value,
                              })
                            }
                            className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500 font-mono text-sm"
                            placeholder="apiVersion: v1&#10;kind: Node&#10;metadata:&#10;  name: node-template"
                          />
                        </div>
                      </div>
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

      {showCreateNodeModal && (
        <div className="fixed z-10 inset-0 overflow-y-auto">
          <div className="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
            <div
              className="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
              onClick={() => setShowCreateNodeModal(false)}
            ></div>

            <div className="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
                <div className="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
                  <h3 className="text-lg leading-6 font-medium text-gray-900 mb-4">
                    Create Node in Node Pool
                  </h3>
                  <div className="space-y-4">
                    <div>
                      <label
                        htmlFor="nodeName"
                        className="block text-sm font-medium text-gray-700"
                      >
                        Node Name (Optional)
                      </label>
                      <input
                        type="text"
                        id="nodeName"
                        value={nodeFormData.name}
                        onChange={(e) =>
                          setNodeFormData({ ...nodeFormData, name: e.target.value })
                        }
                        className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                        placeholder="Leave empty for auto-generated name"
                      />
                      <p className="mt-1 text-sm text-gray-500">
                        Node will be created using the node pool template. Name will be auto-generated if not provided.
                      </p>
                    </div>
                  </div>
                </div>
                <div className="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
                  <button
                    type="button"
                    onClick={() => handleCreateNodeSubmit()}
                    className="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-blue-600 text-base font-medium text-white hover:bg-blue-700 focus:outline-none sm:ml-3 sm:w-auto sm:text-sm"
                  >
                    Create Node
                  </button>
                  <button
                    type="button"
                    onClick={() => setShowCreateNodeModal(false)}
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

export default NodePools;

