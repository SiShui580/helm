import React, { useState } from 'react';
import axios from 'axios';
import { Line } from 'react-chartjs-2';
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend,
} from 'chart.js';

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend
);

function App() {
  const [releaseName, setReleaseName] = useState('');
  const [version, setVersion] = useState('');
  const [chartPath, setChartPath] = useState('');
  const [message, setMessage] = useState('');

  // Deployment flow data
  const deploymentData = {
    labels: ['Start', 'Build', 'Test', 'Deploy', 'Verify'],
    datasets: [
      {
        label: 'Deployment Progress',
        data: [100, 75, 50, 25, 0],
        borderColor: 'rgba(75, 192, 192, 1)',
        backgroundColor: 'rgba(75, 192, 192, 0.2)',
      },
    ],
  };

  const options = {
    responsive: true,
    plugins: {
      legend: {
        position: 'top',
      },
      title: {
        display: true,
        text: 'Deployment Flow Visualization',
      },
    },
  };

  const handleRollback = async (e) => {
    e.preventDefault();
    try {
      const response = await axios.post('/api/rollback', {
        release: releaseName,
        version: version,
      });
      setMessage(response.data);
    } catch (error) {
      setMessage('Rollback failed: ' + error.response.data);
    }
  };

  const handleChartTest = async (e) => {
    e.preventDefault();
    try {
      const response = await axios.post('/api/chart/test', {
        chartPath: chartPath,
      });
      setMessage(response.data);
    } catch (error) {
      setMessage('Chart test failed: ' + error.response.data);
    }
  };

  return (
    <div className="container mt-5">
      <h1 className="mb-4">Helm Dashboard</h1>
      
      {/* Team Collaboration Review Panel */}
      <div className="row mb-5">
        <div className="col-md-6">
          <div className="card">
            <div className="card-header">
              <h2>Team Collaboration Review</h2>
            </div>
            <div className="card-body">
              <form onSubmit={handleRollback}>
                <div className="mb-3">
                  <label className="form-label">Release Name</label>
                  <input
                    type="text"
                    className="form-control"
                    value={releaseName}
                    onChange={(e) => setReleaseName(e.target.value)}
                    required
                  />
                </div>
                <div className="mb-3">
                  <label className="form-label">Version</label>
                  <input
                    type="number"
                    className="form-control"
                    value={version}
                    onChange={(e) => setVersion(e.target.value)}
                    required
                  />
                </div>
                <button type="submit" className="btn btn-primary">
                  Rollback Release
                </button>
              </form>
              
              <form onSubmit={handleChartTest} className="mt-4">
                <div className="mb-3">
                  <label className="form-label">Chart Path</label>
                  <input
                    type="text"
                    className="form-control"
                    value={chartPath}
                    onChange={(e) => setChartPath(e.target.value)}
                    required
                  />
                </div>
                <button type="submit" className="btn btn-secondary">
                  Test Chart
                </button>
              </form>
              
              {message && (
                <div className="mt-4 alert alert-info">
                  {message}
                </div>
              )}
            </div>
          </div>
        </div>
        
        {/* Deployment Flow Visualization */}
        <div className="col-md-6">
          <div className="card">
            <div className="card-header">
              <h2>Deployment Flow</h2>
            </div>
            <div className="card-body">
              <Line data={deploymentData} options={options} />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export default App;