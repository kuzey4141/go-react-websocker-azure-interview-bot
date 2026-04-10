
# Go + React + WebSocket Interview Bot (Azure OpenAI)

A real-time technical interview chat bot built with a Go (Golang) WebSocket backend, a React frontend, and powered by Azure OpenAI (LLM).

This project simulates a technical interview. A backend server written in Go connects to the Azure OpenAI service (using `gpt-4o-mini` in this project) and conducts a real-time "interview" with the React frontend over a persistent WebSocket connection.

---

## 🚀 Tech Stack Used

This project demonstrates a modern full-stack architecture:

* **Backend:**
    * **Go (Golang):** The main server language.
    * **`gorilla/websocket`:** The library managing real-time WebSocket connections.
    * **`godotenv`:** To securely load secret API keys from a `.env` file.
* **Frontend:**
    * **React.js:** For the modern user interface (UI).
    * **Browser WebSocket API:** To establish the persistent connection with the Go backend.
* **AI (The "Brain"):**
    * **Microsoft Azure OpenAI:** Providing the intelligence via the `gpt-4o-mini` model.
* **Project Management:**
    * **`npm` & `concurrently`:** A task runner that allows the `npm run dev` command to start *both* the backend (`go run .`) and the frontend (`npm start`) at the same time.

---

## 🏃‍♂️ How To Run (Local Development)

You need 3 steps to run this project on your local machine.

### 1. Prerequisites

* [Go (Golang)](https://go.dev/doc/install) (v1.18+)
* [Node.js](https://nodejs.org/en) (for React and `npm`)
* An active Azure OpenAI service (with the 3 "ingredients": API Key, Endpoint, and Model Deployment Name)

### 2. Installation

After cloning or downloading the repo:

```bash
# 1. Enter the main project folder
cd go-react-websocket-azure-interview-bot

# 2. Install frontend dependencies
cd frontend
npm install
cd ..

# 3. Install backend dependencies
cd backend
go mod tidy
cd ..
