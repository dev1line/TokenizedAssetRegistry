import React, { useState, useEffect } from "react";
import "./App.css";

function App() {
  const [assets, setAssets] = useState([]);
  const [showForm, setShowForm] = useState(false);
  const [formData, setFormData] = useState({
    id: "",
    name: "",
    description: "",
    owner: "",
    value: "",
  });
  const [message, setMessage] = useState("");
  const [verification, setVerification] = useState(null);

  useEffect(() => {
    loadAssets();
  }, []);

  const loadAssets = async () => {
    try {
      // Call the bridge service API
      const response = await fetch("http://localhost:8080/api/assets", {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
        },
      });

      if (response.ok) {
        const data = await response.json();
        setAssets(data || []);
      } else {
        console.error("Error loading assets:", response.statusText);
        setMessage("No assets found or bridge service not available");
        setAssets([]);
      }
    } catch (error) {
      console.error("Error loading assets:", error);
      setMessage(
        "Error connecting to bridge service. Make sure it's running on http://localhost:8080"
      );
      setAssets([]);
    }
  };

  const handleInputChange = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setMessage("");

    try {
      const response = await fetch("http://localhost:8080/api/assets", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          id: formData.id,
          name: formData.name,
          description: formData.description,
          owner: formData.owner,
          value: formData.value,
        }),
      });

      if (response.ok) {
        const data = await response.json();
        setMessage("Asset created successfully! Hash proof: " + data.hashProof);
        setShowForm(false);
        setFormData({
          id: "",
          name: "",
          description: "",
          owner: "",
          value: "",
        });
        // Reload assets to show the new one
        await loadAssets();
      } else {
        const errorData = await response.json();
        setMessage("Error creating asset: " + errorData.message);
      }
    } catch (error) {
      console.error("Error creating asset:", error);
      setMessage(
        "Error creating asset. Make sure the bridge service is running."
      );
    }
  };

  const handleVerify = async (assetId) => {
    try {
      const response = await fetch(
        `http://localhost:8080/api/assets/${assetId}/verify`,
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
          },
        }
      );

      if (response.ok) {
        const data = await response.json();
        setVerification({
          id: assetId,
          valid: data.valid,
          reason: data.reason,
        });
        setMessage("Asset verification completed");
      } else {
        const errorData = await response.json();
        setVerification({
          id: assetId,
          valid: false,
          reason: errorData.message || "Verification failed",
        });
        setMessage("Asset verification failed");
      }
    } catch (error) {
      console.error("Error verifying asset:", error);
      setMessage(
        "Error verifying asset. Make sure the bridge service is running."
      );
    }
  };

  return (
    <div className="App">
      <header className="App-header">
        <h1>🏗️ Tokenized Asset Registry</h1>
        <p>Hybrid Public–Private Blockchain System</p>
      </header>

      <div className="container">
        {message && (
          <div
            className={`message ${
              message.includes("Error") ? "error" : "success"
            }`}>
            {message}
          </div>
        )}

        <div className="actions">
          <button
            onClick={() => setShowForm(!showForm)}
            className="btn btn-primary">
            {showForm ? "Cancel" : "+ Create New Asset"}
          </button>
        </div>

        {showForm && (
          <form className="asset-form" onSubmit={handleSubmit}>
            <h2>Create New Asset</h2>
            <div className="form-group">
              <label>Asset ID</label>
              <input
                type="text"
                name="id"
                value={formData.id}
                onChange={handleInputChange}
                required
              />
            </div>
            <div className="form-group">
              <label>Name</label>
              <input
                type="text"
                name="name"
                value={formData.name}
                onChange={handleInputChange}
                required
              />
            </div>
            <div className="form-group">
              <label>Description</label>
              <textarea
                name="description"
                value={formData.description}
                onChange={handleInputChange}
                rows="3"
                required
              />
            </div>
            <div className="form-group">
              <label>Owner</label>
              <input
                type="text"
                name="owner"
                value={formData.owner}
                onChange={handleInputChange}
                required
              />
            </div>
            <div className="form-group">
              <label>Value (USD)</label>
              <input
                type="number"
                name="value"
                value={formData.value}
                onChange={handleInputChange}
                required
              />
            </div>
            <button type="submit" className="btn btn-success">
              Create Asset
            </button>
          </form>
        )}

        <div className="assets-grid">
          {assets.map((asset) => (
            <div key={asset.id} className="asset-card">
              <div className="asset-header">
                <h3>{asset.name}</h3>
                <span className={`status status-${asset.status}`}>
                  {asset.status}
                </span>
              </div>
              <div className="asset-details">
                <p className="asset-description">{asset.description}</p>
                <div className="asset-info">
                  <div>
                    <strong>Asset ID:</strong> {asset.id}
                  </div>
                  <div>
                    <strong>Owner:</strong> {asset.owner}
                  </div>
                  <div>
                    <strong>Value:</strong> $
                    {parseInt(asset.value).toLocaleString()}
                  </div>
                </div>
                <div className="asset-proof">
                  <strong>Hash Proof:</strong>
                  <code>{asset.hashProof}</code>
                </div>
              </div>
              <div className="asset-actions">
                <button
                  onClick={() => handleVerify(asset.id)}
                  className="btn btn-verify">
                  🔍 Verify Integrity
                </button>
                {verification && verification.id === asset.id && (
                  <div
                    className={`verification-result ${
                      verification.valid ? "valid" : "invalid"
                    }`}>
                    ✓ {verification.reason}
                  </div>
                )}
              </div>
            </div>
          ))}
        </div>

        {assets.length === 0 && (
          <div className="empty-state">
            <p>No assets found. Create your first asset to get started!</p>
          </div>
        )}
      </div>

      <footer className="App-footer">
        <p>
          <strong>Hybrid Architecture:</strong>
          <br />
          Private Chain: Hyperledger Fabric | Public Chain: Cosmos SDK
          <br />
          Bridge Service: Go (gRPC)
        </p>
      </footer>
    </div>
  );
}

export default App;
