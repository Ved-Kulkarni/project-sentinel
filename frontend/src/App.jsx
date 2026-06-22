import { useEffect, useState } from "react";
import "./App.css";

function App() {
  const [metrics, setMetrics] = useState({
    requests: 0,
    failures: 0,
    state: "CLOSED",
    route: "PRIMARY",
  });

  useEffect(() => {
    const socket = new WebSocket(
      "ws://localhost:8080/ws"
    );

    socket.onmessage = (event) => {
      const data = JSON.parse(
        event.data
      );

      setMetrics(data);
    };

    socket.onerror = (error) => {
      console.log(error);
    };

    return () => {
      socket.close();
    };
  }, []);

  const stateClass =
    metrics.state === "OPEN"
      ? "open"
      : metrics.state === "HALF_OPEN"
      ? "halfopen"
      : "closed";

  return (
    <div className="container">
      <h1>Project Sentinel</h1>

      <div className="cards">

        <div className="card">
          <h2>Circuit State</h2>
          <p className={stateClass}>
            {metrics.state}
          </p>
        </div>

        <div className="card">
          <h2>Requests</h2>
          <p>{metrics.requests}</p>
        </div>

        <div className="card">
          <h2>Failures</h2>
          <p>{metrics.failures}</p>
        </div>

        <div className="card">
          <h2>Route</h2>
          <p>{metrics.route}</p>
        </div>

      </div>
    </div>
  );
}

export default App;