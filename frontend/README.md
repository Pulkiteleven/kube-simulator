# KWOK Simulator Frontend

A modern React frontend application for managing KWOK (Kubernetes WithOut Kubelet) simulator resources.

## Features

- **Clusters Management**: Create, view, and delete Kubernetes clusters
- **Node Pools Management**: Create and manage node pool configurations with YAML templates
- **Simulations Management**: Create simulations and start them with resource overrides

## Getting Started

### Prerequisites

- Node.js 18+ and npm/yarn

### Installation

1. Install dependencies:
```bash
npm install
```

2. Start the development server:
```bash
npm run dev
```

The application will be available at `http://localhost:3000`

### Configuration

The frontend is configured to proxy API requests to `http://localhost:8080` by default. You can change this by:

1. Setting the `VITE_API_BASE_URL` environment variable
2. Or modifying the `API_BASE_URL` in `src/services/api.js`

### Building for Production

```bash
npm run build
```

The production build will be in the `dist` directory.

## Project Structure

```
frontend/
├── src/
│   ├── pages/
│   │   ├── Dashboard.jsx      # Main dashboard with stats
│   │   ├── Clusters.jsx       # Cluster management
│   │   ├── NodePools.jsx      # Node pool management
│   │   └── Simulations.jsx    # Simulation management
│   ├── services/
│   │   └── api.js             # API service layer
│   ├── App.jsx                # Main app component with routing
│   ├── main.jsx               # Entry point
│   └── index.css              # Global styles
├── index.html
├── package.json
├── vite.config.js
└── tailwind.config.js
```

## Usage

### Clusters

- View all clusters on the Clusters page
- Create new clusters with a name
- Delete clusters (with confirmation)

### Node Pools

- Create node pools using either:
  - **JSON API**: Provide node taint information (key, value, effect)
  - **Form API**: Upload a YAML file or paste YAML content directly
- View all node pools and their configurations
- Delete node pools

### Simulations

- Create simulations with:
  - Start and end dates
  - Node taint information
  - Local node pool and cluster names
  - Cluster identifier
- View all simulations
- Start simulations with resource overrides:
  - Add multiple resource overrides for different deployments
  - Specify CPU and memory limits and requests for each override

## API Integration

The frontend integrates with the KWOK Simulator backend API:

- `GET /api/v1/clusters` - List clusters
- `POST /api/v1/clusters` - Create cluster
- `GET /api/v1/clusters/:id` - Get cluster
- `DELETE /api/v1/clusters/:id` - Delete cluster
- `GET /api/v1/nodepools` - List node pools
- `POST /api/v1/nodepools` - Create node pool (JSON)
- `POST /api/v1/nodepools/form` - Create node pool (Form)
- `GET /api/v1/nodepools/:id` - Get node pool
- `DELETE /api/v1/nodepools/:id` - Delete node pool
- `GET /api/v1/simulation/simulations` - List simulations
- `POST /api/v1/simulation/createSimulation` - Create simulation
- `POST /api/v1/simulation/startSimulation` - Start simulation with overrides

## Technologies

- **React 18** - UI library
- **React Router** - Routing
- **Vite** - Build tool
- **Tailwind CSS** - Styling
- **Axios** - HTTP client
- **date-fns** - Date formatting

