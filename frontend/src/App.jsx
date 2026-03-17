import { useState } from "react";
import axios from "axios";

function App() {
  const [matrix, setMatrix] = useState("[[1,2],[3,4]]");
  const [result, setResult] = useState(null);

  const handleSubmit = async () => {
    try {
      const parsed = JSON.parse(matrix);

      const res = await axios.post("http://localhost:4000/process", parsed);

      setResult(res.data);
    } catch (err) {
      alert("Error en la solicitud");
      console.error(err);
    }
  };

  return (
    <div style={{ padding: "20px" }}>
      <h1>Matrix QR Processor</h1>

      <textarea
        rows="5"
        cols="40"
        value={matrix}
        onChange={(e) => setMatrix(e.target.value)}
      />

      <br /><br />

      <button onClick={handleSubmit}>Procesar</button>

      {result && (
        <div style={{ marginTop: "20px" }}>
          <h2>Resultados</h2>
          <pre>{JSON.stringify(result, null, 2)}</pre>
        </div>
      )}
    </div>
  );
}

export default App;