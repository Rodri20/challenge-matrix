# 🚀 Challenge Matrix – Microservices Architecture

## 📌 Overview

This project implements a **microservices architecture** where a Go API performs matrix factorization (QR decomposition) and a Node.js API calculates statistical metrics from the result.

A React frontend is included to interact with the system in a simple and visual way.

---

## 🧱 Architecture

```
Frontend (React)
        ↓
Go API (Fiber - Port 4000)
        ↓ (JWT Auth)
Node API (Express - Port 3000)
```

---

## ⚙️ Technologies Used

* 🟦 Go (Fiber)
* 🟩 Node.js (Express)
* ⚛️ React (Vite)
* 🐳 Docker & Docker Compose
* 🔐 JWT Authentication
* 📊 Gonum (Linear Algebra)

---

## 🧠 How It Works

1. The user inputs a matrix in the frontend.
2. The Go API:

   * Receives the matrix
   * Performs QR factorization
   * Sends matrices **Q** and **R** to Node API
3. The Node API:

   * Validates JWT token
   * Flattens the matrices
   * Computes:

     * Max
     * Min
     * Sum
     * Average
4. The result is returned to the frontend.

---

## 🔐 Security

* JWT authentication is implemented between microservices.
* Only the Go API can access the Node API.
* The Node API is protected via middleware.

---

## ▶️ Getting Started

### 1. Clone the repository

```
git clone https://github.com/YOUR-USERNAME/challenge-matrix.git
cd challenge-matrix
```

---

### 2. Run with Docker

```
docker-compose up --build
```

---

### 3. Access the applications

* 🌐 Frontend: http://localhost:5173
* 🚀 Go API: http://localhost:4000/process

---

## 🧪 Example Request

```
POST /process
```

Body:

```json
[
  [1, 2],
  [3, 4]
]
```

---

## 📊 Example Response

```json
{
  "max": 0.31,
  "min": -4.42,
  "avg": -1.26,
  "sum": -10.11
}
```

---

## ⚠️ Challenges Faced

* Handling CORS between frontend and backend
* Case sensitivity issues in JSON between Go and Node
* Switching from `http.Post` to `http.NewRequest` to support JWT headers

---

## 🚀 Possible Improvements

* Add Swagger documentation
* Use environment variables for secrets
* Implement logging and monitoring
* Deploy to cloud (Render / Railway)

---

## 👨‍💻 Author

**Luis Rodrigo Mora Torres**
Software Engineer

---

## ⭐ Final Notes

This project demonstrates:

* Microservices communication
* Secure API design
* Mathematical computation with Go
* Fullstack integration

---
