# KWOK Simulator

A comprehensive Kubernetes simulator application that uses KWOK (Kubernetes WithOut Kubelet) to simulate Kubernetes clusters, nodes, pods, and deployments. This application provides a full-stack solution with a Go backend API and a React frontend for managing and simulating Kubernetes resources.

## Table of Contents

- [Overview](#overview)
- [Prerequisites](#prerequisites)
- [Installation Guide](#installation-guide)
  - [1. Install Go](#1-install-go)
  - [2. Install Node.js and npm](#2-install-nodejs-and-npm)
  - [3. Install MySQL](#3-install-mysql)
  - [4. Install kubectl](#4-install-kubectl)
  - [5. Install KWOK](#5-install-kwok)
- [Project Setup](#project-setup)
  - [1. Clone the Repository](#1-clone-the-repository)
  - [2. Database Setup](#2-database-setup)
  - [3. Backend Configuration](#3-backend-configuration)
  - [4. Frontend Configuration](#4-frontend-configuration)
- [Running the Application](#running-the-application)
  - [Start the Backend](#start-the-backend)
  - [Start the Frontend](#start-the-frontend)
- [Verification](#verification)
- [Troubleshooting](#troubleshooting)
- [Project Structure](#project-structure)
- [API Endpoints](#api-endpoints)

## Overview

KWOK Simulator is a tool for simulating Kubernetes clusters without the overhead of running actual kubelets. It allows you to:

- Create and manage Kubernetes clusters using KWOK
- Manage node pools and nodes
- Create and schedule pods
- Manage deployments
- Run scaling simulations
- Monitor cluster resources

## Prerequisites

Before setting up the project, ensure you have the following installed on your machine:

- **Go** 1.21 or higher
- **Node.js** 18+ and npm/yarn
- **MySQL** 5.7+ or 8.0+
- **kubectl** (Kubernetes command-line tool)
- **KWOK** (KWOK controller and kwokctl)

## Installation Guide

### 1. Install Go

#### macOS (using Homebrew)
```bash
brew install go
```

#### Linux (Ubuntu/Debian)
```bash
sudo apt update
sudo apt install golang-go
```

#### Linux (Fedora/RHEL)
```bash
sudo dnf install golang
```

#### Verify Installation
```bash
go version
# Should output: go version go1.21.x ...
```

### 2. Install Node.js and npm

#### macOS (using Homebrew)
```bash
brew install node
```

#### Linux (Ubuntu/Debian)
```bash
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs
```

#### Linux (Fedora/RHEL)
```bash
sudo dnf install nodejs npm
```

#### Verify Installation
```bash
node --version  # Should be v18.x or higher
npm --version
```

### 3. Install MySQL

#### macOS (using Homebrew)
```bash
brew install mysql
brew services start mysql
```

#### Linux (Ubuntu/Debian)
```bash
sudo apt update
sudo apt install mysql-server
sudo systemctl start mysql
sudo systemctl enable mysql
```

#### Linux (Fedora/RHEL)
```bash
sudo dnf install mysql-server
sudo systemctl start mysqld
sudo systemctl enable mysqld
```

#### Secure MySQL Installation (First Time Setup)
```bash
sudo mysql_secure_installation
```

#### Create Database and User
```bash
mysql -u root -p
```

Then run the following SQL commands:
```sql
CREATE DATABASE kwok_simulator;
CREATE USER 'kwok'@'localhost' IDENTIFIED BY 'password';
GRANT ALL PRIVILEGES ON kwok_simulator.* TO 'kwok'@'localhost';
FLUSH PRIVILEGES;
EXIT;
```

**Note:** If you prefer to use the root user, you can skip creating a new user and use root credentials in the configuration.

### 4. Install kubectl

#### macOS (using Homebrew)
```bash
brew install kubectl
```

#### Linux
```bash
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
sudo install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl
```

#### Verify Installation
```bash
kubectl version --client
```

### 5. Install KWOK

KWOK consists of two components:
- **kwok**: The controller that simulates nodes and pods
- **kwokctl**: The command-line tool for managing KWOK clusters

#### macOS (using Homebrew)
```bash
brew install kwok
```

#### Linux/macOS (Manual Installation)
```bash
# Download kwokctl
wget https://github.com/kubernetes-sigs/kwok/releases/latest/download/kwokctl-$(go env GOOS)-$(go env GOARCH)
chmod +x kwokctl-$(go env GOOS)-$(go env GOARCH)
sudo mv kwokctl-$(go env GOOS)-$(go env GOARCH) /usr/local/bin/kwokctl

# Download kwok controller
wget https://github.com/kubernetes-sigs/kwok/releases/latest/download/kwok-$(go env GOOS)-$(go env GOARCH)
chmod +x kwok-$(go env GOOS)-$(go env GOARCH)
sudo mv kwok-$(go env GOOS)-$(go env GOARCH) /usr/local/bin/kwok
```

#### Verify Installation
```bash
kwokctl version
kwok version
```

## Project Setup

### 1. Clone the Repository

```bash
git clone <repository-url>
cd kube-simulator
```

### 2. Database Setup

The application uses MySQL to store cluster metadata, node pools, nodes, pods, deployments, and simulation data. The database schema is automatically created when you first run the application.

**Important:** Make sure MySQL is running before starting the backend.

#### Verify MySQL Connection
```bash
mysql -u kwok -p -e "USE kwok_simulator; SHOW TABLES;"
```

If the database doesn't exist yet, create it:
```bash
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS kwok_simulator;"
```

### 3. Backend Configuration

#### Install Go Dependencies
```bash
go mod download
```

#### Configure Environment Variables

Create or edit the `app.env` file in the root directory:

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=3306
DB_NAME=kwok_simulator
DB_USER=kwok
DB_PASSWORD=password

# Server Configuration
SERVER_HOST=localhost
SERVER_PORT=8080
```

**Note:** Update `DB_USER` and `DB_PASSWORD` to match your MySQL credentials.

#### Verify Backend Setup
```bash
# Test database connection (optional)
go run cmd/kwok-simulator/main.go
# Press Ctrl+C to stop after verifying it connects
```

### 4. Frontend Configuration

#### Install Frontend Dependencies
```bash
cd frontend
npm install
cd ..
```

#### Frontend Environment (Optional)

The frontend is configured to proxy API requests to `http://localhost:8080` by default. If you need to change this:

1. Create a `.env` file in the `frontend/` directory:
```bash
VITE_API_BASE_URL=http://localhost:8080/api/v1
```

2. Or modify the proxy settings in `frontend/vite.config.js`

## Running the Application

### Start the Backend

1. **Ensure MySQL is running:**
   ```bash
   # macOS
   brew services start mysql
   
   # Linux
   sudo systemctl start mysql
   ```

2. **Start the backend server:**
   ```bash
   go run cmd/kwok-simulator/main.go
   ```

   Or build and run:
   ```bash
   go build -o kwok-simulator cmd/kwok-simulator/main.go
   ./kwok-simulator
   ```

   The backend should start on `http://localhost:8080`

3. **Verify backend is running:**
   ```bash
   curl http://localhost:8080/health
   ```

   Expected response:
   ```json
   {"status":"ok"}
   ```

### Start the Frontend

1. **Open a new terminal window** (keep the backend running)

2. **Navigate to the frontend directory:**
   ```bash
   cd frontend
   ```

3. **Start the development server:**
   ```bash
   npm run dev
   ```

   The frontend should start on `http://localhost:3000`

4. **Open your browser:**
   Navigate to `http://localhost:3000`

## Verification

### 1. Check Backend Health
```bash
curl http://localhost:8080/health
```

### 2. Check Database Connection
The backend logs should show:
```
Successfully connected to database
Database migration completed successfully
```

### 3. Check Frontend
- Open `http://localhost:3000` in your browser
- You should see the KWOK Simulator dashboard

### 4. Create a Test Cluster
Using the frontend UI or API:
```bash
curl -X POST http://localhost:8080/api/v1/clusters \
  -H "Content-Type: application/json" \
  -d '{"name": "test-cluster"}'
```

## Troubleshooting

### Database Connection Issues

**Problem:** `Access denied for user 'kwok'@'localhost'`

**Solution:**
1. Verify MySQL user exists:
   ```bash
   mysql -u root -p -e "SELECT User, Host FROM mysql.user WHERE User='kwok';"
   ```

2. If user doesn't exist, create it:
   ```sql
   CREATE USER 'kwok'@'localhost' IDENTIFIED BY 'password';
   GRANT ALL PRIVILEGES ON kwok_simulator.* TO 'kwok'@'localhost';
   FLUSH PRIVILEGES;
   ```

**Problem:** `Can't connect to MySQL server`

**Solution:**
1. Check if MySQL is running:
   ```bash
   # macOS
   brew services list
   
   # Linux
   sudo systemctl status mysql
   ```

2. Start MySQL if not running:
   ```bash
   # macOS
   brew services start mysql
   
   # Linux
   sudo systemctl start mysql
   ```

**Problem:** MySQL 8.0 authentication error

**Solution:**
If you're using MySQL 8.0 with root user, you may need to use `mysql_native_password`:
```sql
ALTER USER 'root'@'localhost' IDENTIFIED WITH mysql_native_password BY 'your_password';
FLUSH PRIVILEGES;
```

### KWOK/kubectl Issues

**Problem:** `kwokctl: command not found`

**Solution:**
1. Verify KWOK is installed:
   ```bash
   which kwokctl
   ```

2. If not found, reinstall KWOK (see [Install KWOK](#5-install-kwok))

**Problem:** `kubectl: command not found`

**Solution:**
1. Verify kubectl is installed:
   ```bash
   which kubectl
   ```

2. If not found, reinstall kubectl (see [Install kubectl](#4-install-kubectl))

**Problem:** `context not found` or cluster connection issues

**Solution:**
1. List available KWOK clusters:
   ```bash
   kwokctl get clusters
   ```

2. Create a cluster if none exists:
   ```bash
   kwokctl create cluster --name test-cluster
   ```

3. Set kubectl context:
   ```bash
   kubectl config use-context kwok-test-cluster
   ```

### Port Conflicts

**Problem:** `bind: address already in use` (port 8080)

**Solution:**
1. Find the process using port 8080:
   ```bash
   # macOS/Linux
   lsof -i :8080
   ```

2. Kill the process or change the port in `app.env`:
   ```
   SERVER_PORT=8081
   ```

**Problem:** Frontend port 3000 already in use

**Solution:**
1. Change the port in `frontend/vite.config.js`:
   ```javascript
   server: {
     port: 3001,
     // ...
   }
   ```

### Go Module Issues

**Problem:** `go: cannot find module providing package`

**Solution:**
```bash
go mod tidy
go mod download
```

### Frontend Build Issues

**Problem:** `npm install` fails

**Solution:**
```bash
cd frontend
rm -rf node_modules package-lock.json
npm cache clean --force
npm install
```

**Problem:** Frontend can't connect to backend

**Solution:**
1. Verify backend is running on port 8080
2. Check `frontend/vite.config.js` proxy configuration
3. Verify CORS settings in `routes/router.go`

## Project Structure

```
kube-simulator/
├── cmd/
│   └── kwok-simulator/
│       └── main.go                 # Application entry point
├── frontend/                      # React frontend application
│   ├── src/
│   │   ├── pages/                # Page components
│   │   ├── services/             # API service layer
│   │   └── App.jsx               # Main app component
│   ├── package.json
│   └── vite.config.js
├── internal/
│   ├── api/                      # API handlers
│   ├── models/                   # Data models
│   ├── simulator/                # KWOK simulation logic
│   └── constants/                # Application constants
├── pkg/
│   ├── db/                       # Database connection and models
│   ├── logger/                   # Logging utilities
│   └── victoria-metrics/         # Metrics client
├── routes/                       # API route definitions
├── init/                         # Configuration initialization
├── app.env                       # Environment variables
├── go.mod                        # Go dependencies
└── README.md                     # This file
```

## API Endpoints

### Health Check
- `GET /health` - Health check endpoint

### Clusters
- `POST /api/v1/clusters` - Create a new cluster
- `GET /api/v1/clusters` - List all clusters
- `GET /api/v1/clusters/:id` - Get cluster details
- `GET /api/v1/clusters/current` - Get current cluster
- `POST /api/v1/clusters/switch` - Switch cluster context
- `DELETE /api/v1/clusters/:id` - Delete a cluster

### Node Pools
- `POST /api/v1/nodepools` - Create a node pool
- `POST /api/v1/nodepools/form` - Create node pool from form
- `GET /api/v1/nodepools` - List all node pools
- `GET /api/v1/nodepools/:id` - Get node pool details
- `POST /api/v1/nodepools/:id/nodes` - Create node in pool
- `DELETE /api/v1/nodepools/:id` - Delete a node pool

### Deployments
- `POST /api/v1/deployments` - Create a deployment
- `GET /api/v1/deployments` - List deployments
- `GET /api/v1/deployments/:id` - Get deployment details
- `DELETE /api/v1/deployments/:id` - Delete a deployment

### Pods
- `POST /api/v1/pods` - Create a pod
- `GET /api/v1/pods` - List pods
- `GET /api/v1/pods/:id` - Get pod details
- `GET /api/v1/pods/pending` - Get unscheduled pods
- `POST /api/v1/pods/schedule` - Schedule pending pods
- `DELETE /api/v1/pods/:id` - Delete a pod

### Nodes
- `GET /api/v1/nodes` - List all nodes

## Development

### Running Tests
```bash
# Backend tests
go test ./...

# Frontend tests (if configured)
cd frontend
npm test
```

### Building for Production

**Backend:**
```bash
go build -o kwok-simulator cmd/kwok-simulator/main.go
```

**Frontend:**
```bash
cd frontend
npm run build
# Output will be in frontend/dist/
```

## Additional Resources

- [KWOK Documentation](https://kwok.sigs.k8s.io/)
- [Kubernetes Documentation](https://kubernetes.io/docs/)
- [Go Documentation](https://go.dev/doc/)
- [React Documentation](https://react.dev/)

## Support

For issues and questions:
1. Check the [Troubleshooting](#troubleshooting) section
2. Review application logs
3. Check database connection and MySQL logs
4. Verify all prerequisites are installed correctly

---

**Happy Simulating! 🚀**

