# AI Coach - Backend (Go)

The backend service for the AI Teaching Coach application. It handles audio processing, interacts with the Gemini API to transcribe and analyze the audio against the TEACH framework, and manages data for the frontend application.

![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
![Docker](https://img.shields.io/badge/docker-%230db7ed.svg?style=for-the-badge&logo=docker&logoColor=white)

## Features
*   **AI Analysis Integration**: Uses Google's Gemini API to parse and analyze classroom audio.
*   **Data Models**: Manages lessons, user profiles, and assessment reports.
*   **RESTful API**: Serves JSON endpoints for the Flutter frontend application.

## Getting Started

### Prerequisites

*   **Docker Desktop** (for running the backend services)
*   **Go 1.22+**
*   **Gemini API Key** (Get one from [Google AI Studio](https://aistudio.google.com/))

### Setup

The backend logic, Database (Postgres), and Storage (MinIO) are containerized for easy setup.

1.  Copy `.env.example` to `.env`:
    ```bash
    cp .env.example .env
    ```
2.  Open `.env` and add your actual API keys (such as `GEMINI_API_KEY`).
3.  Start the services:
    ```bash
    docker-compose up -d --build
    ```
4.  Verify the backend is running by navigating your browser to `http://localhost:8080/api/v1/health`.

### Testing

To run the backend tests:
```bash
go test ./...
```
