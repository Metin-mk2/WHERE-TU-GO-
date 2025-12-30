# API Handler Service (Archived)

> [!CAUTION]
> **ARCHIVED PROJECT**: This repository is part of a legacy project and is no longer actively maintained.

The `api_handler` is a central Go-based microservice that acts as a **Gateway** and coordinator. It is one of three core components of the original project:
1. **Frontend**: The user interface.
2. **API Handler (This Service)**: The central gateway for logic and routing.
3. **Database Service**: The persistence layer.

> [!IMPORTANT]
> This service **cannot be run standalone**. It requires the accompanying Frontend and Database services, as well as specific external network configurations, to function correctly.

## Tech Stack
- **Language**: Go (v1.23.0)
- **Communication**: gRPC (for internal service communication), REST (for frontend communication)
- **Containerization**: Docker & Docker Compose
- **Key Dependencies**:
  - `github.com/joho/godotenv` for environment variable management.
  - `github.com/rs/cors` for handling Cross-Origin Resource Sharing.
  - `google.golang.org/grpc` for gRPC interactions.

## Project Structure
- `main.go`: Application entry point, initializes the HTTP server and sets up routes.
- `login_and_register/`: Logic for user authentication and account creation.
- `routing/`: Handles campus building information and navigation routing.
- `bvg/`: Integration with BVG (Berlin public transport) for arrival information.
- `weather/`: Integration with weather APIs.
- `proto/`: Contains gRPC protocol buffer definitions and generated code.
- `contracts/`: Interface and contract definitions for service interactions.

## Endpoints
| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/login` | POST | Authenticates a user and returns a session/token. |
| `/register` | POST | Creates a new user account. |
| `/buildings` | GET | Retrieves a list of campus buildings. |
| `/routing` | POST | Calculates a route between specified locations. |

## Setup & Running
### Prerequisites
- Go installed locally OR Docker and Docker Compose.
- An `.env` file containing the `SERVER_PORT`.


> [!NOTE]
> The Docker setup assumes an external network named `db_lord-kingdom` is available for database connectivity.

## Testing
A testing website for the login and registration flows can be found in `login_and_register/testing_website`.
