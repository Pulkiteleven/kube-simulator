import axios from 'axios';

// Use relative URL in development (for vite proxy) or absolute URL from env
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api/v1';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add request interceptor for logging
api.interceptors.request.use(
  (config) => {
    console.log('🚀 API Request:', {
      method: config.method?.toUpperCase(),
      url: config.url,
      baseURL: config.baseURL,
      fullURL: `${config.baseURL}${config.url}`,
      data: config.data,
    });
    return config;
  },
  (error) => {
    console.error('❌ Request Error:', error);
    return Promise.reject(error);
  }
);

// Add response interceptor for logging
api.interceptors.response.use(
  (response) => {
    console.log('✅ API Response:', {
      status: response.status,
      url: response.config.url,
      data: response.data,
    });
    return response;
  },
  (error) => {
    console.error('❌ API Error Response:', {
      status: error.response?.status,
      statusText: error.response?.statusText,
      url: error.config?.url,
      data: error.response?.data,
      message: error.message,
    });
    return Promise.reject(error);
  }
);

// Health check (note: this endpoint is at /health, not /api/v1/health)
// Use relative URL for proxy or absolute from env
const HEALTH_CHECK_URL = import.meta.env.VITE_API_BASE_URL 
  ? `${import.meta.env.VITE_API_BASE_URL.replace('/api/v1', '')}/health`
  : '/health';
export const healthCheck = () => axios.get(HEALTH_CHECK_URL);

// Clusters API
export const createCluster = (data) => api.post('/clusters', data);
export const listClusters = () => api.get('/clusters');
export const getCluster = (id) => api.get(`/clusters/${id}`);
export const deleteCluster = (id) => api.delete(`/clusters/${id}`);
export const getCurrentCluster = () => api.get('/clusters/current');
export const switchCluster = (clusterName) => api.post('/clusters/switch', { clusterName });

// Node Pools API
export const createNodePool = (data) => api.post('/nodepools', data);
export const createNodePoolFromForm = (formData) => {
  return api.post('/nodepools/form', formData, {
    headers: {
      'Content-Type': 'multipart/form-data',
    },
  });
};
export const listNodePools = () => api.get('/nodepools');
export const getNodePool = (id) => api.get(`/nodepools/${id}`);
export const deleteNodePool = (id) => api.delete(`/nodepools/${id}`);
export const createNodeInPool = (nodePoolId, data) => {
  console.log('createNodeInPool called with:', { nodePoolId, data });
  const url = `/nodepools/${nodePoolId}/nodes`;
  console.log('POST URL:', url);
  return api.post(url, data);
};

// Deployments API
export const createDeployment = (data) => api.post('/deployments', data);
export const listDeployments = (namespace) => {
  const url = namespace ? `/deployments?namespace=${namespace}` : '/deployments';
  return api.get(url);
};
export const getDeployment = (id, namespace) => {
  const url = namespace ? `/deployments/${id}?namespace=${namespace}` : `/deployments/${id}`;
  return api.get(url);
};
export const deleteDeployment = (id, namespace) => {
  const url = namespace ? `/deployments/${id}?namespace=${namespace}` : `/deployments/${id}`;
  return api.delete(url);
};

// Pods API
export const createPod = (data) => api.post('/pods', data);
export const listPods = (clusterId, namespace) => {
  const params = new URLSearchParams();
  if (clusterId) params.append('clusterId', clusterId);
  if (namespace) params.append('namespace', namespace);
  const url = params.toString() ? `/pods?${params.toString()}` : '/pods';
  return api.get(url);
};
export const getPod = (id) => api.get(`/pods/${id}`);
export const deletePod = (id) => api.delete(`/pods/${id}`);
export const getPendingPods = () => api.get('/pods/pending');
export const schedulePendingPods = (nodePoolId) => api.post(`/pods/schedule?nodePoolId=${nodePoolId}`);

// Nodes API
export const listNodes = () => api.get('/nodes');

export default api;

