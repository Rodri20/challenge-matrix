const express = require("express");
const jwt = require("jsonwebtoken");

const app = express();
app.use(express.json());

const SECRET = "supersecreto";

function verifyToken(req, res, next) {
  const authHeader = req.headers["authorization"];

  if (!authHeader) {
    return res.status(403).json({ error: "Token requerido" });
  }

  const token = authHeader.split(" ")[1];

  try {
    jwt.verify(token, SECRET);
    next();
  } catch (err) {
    return res.status(401).json({ error: "Token inválido" });
  }
}

app.post("/stats", verifyToken, (req, res) => {
  const { Q, R } = req.body;

  if (!Q || !R) {
    return res.status(400).json({ error: "Datos inválidos" });
  }

  const data = [...Q.flat(), ...R.flat()];

  const max = Math.max(...data);
  const min = Math.min(...data);
  const sum = data.reduce((a, b) => a + b, 0);
  const avg = sum / data.length;

  res.json({ max, min, sum, avg });
});

app.listen(3000, () => {
  console.log("Node API running on port 3000");
});