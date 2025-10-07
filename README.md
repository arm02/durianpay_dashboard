# Durianpay Dashboard - Payment Monitoring System

A full-stack application for Customer Support and Operations teams to monitor incoming payments with role-based access control.

### Application Installation & Overview Video (Click Thumbnail) :

[![DurianPay Dashboard](https://res.cloudinary.com/dzvyafhg1/image/upload/v1759768762/samples/thumbnail_durian_pay.png)](https://player.cloudinary.com/embed/?cloud_name=dzvyafhg1&public_id=samples%2FDurian_Pay_Dashboard_Overview&profile=cld-default)

## 🏗️ Architecture Overview

This project follows **Clean Architecture** principles with clear separation of concerns:

### Backend (Go)

- **Domain Layer**: Core business entities and rules
- **Use Case Layer**: Application business logic
- **Infrastructure Layer**: Data persistence and external services
- **Delivery Layer**: HTTP handlers and middleware

### Frontend (Vue.js + TypeScript)

- **Presentation Layer**: Vue components and pages
- **Application Layer**: Pinia stores and business logic
- **Infrastructure Layer**: HTTP client and external services
- **Utils Layer**: Common utilities and helpers

## 🚀 Features

### Authentication & Authorization

- ✅ JWT-based authentication
- ✅ Role-based access control
- ✅ Protected routes and middleware
- ✅ Automatic token refresh handling

### Payment Management

- ✅ Paginated payment listing with sorting
- ✅ Status filtering
- ✅ Payment ID search functionality
- ✅ Real-time payment summary dashboard
- ✅ Payment review functionality (Operation role only)

### User Interface

- ✅ Native Styling Design
- ✅ Intuitive table with sorting and pagination
- ✅ Role-based UI elements
- ✅ Toast notifications for user feedback
- ✅ Loading states and error handling

### Technical Features

- ✅ RESTful API design with OpenAPI & Swagger documentation
- ✅ Unit Test Coverage
- ✅ Clean code with proper error handling

## 📋 Prerequisites

Before you begin, ensure you have the following installed:

- **Go** v1.21 or higher
- **Node.js** v18 or higher
- **npm** or **yarn**
- **Make** (for using Makefiles)
- **Git**

## 🛠️ Quick Start

### Option 1: Automated Setup (Recommended)

```bash
# Clone and setup everything automatically
git clone <repository-url>
cd durianpay-dashboard
make setup         # Install all dependencies
make dev           # Start both backend and frontend
make test-coverage # Unit test both backend and frontend
```

### Option 2: Manual Setup

#### 1. Clone the Repository

```bash
git clone <repository-url>
cd durianpay-dashboard
```

#### 2. Backend Setup

```bash
cd backend

# Download and install Go dependencies
go mod download
go mod tidy

# Start the server
go run ./cmd/main.go
# OR use Make
make run
```

The backend will start on `http://localhost:8080`

**Expected output:**

```
Starting server on port 8080
API available at: http://localhost:8080/dashboard/v1
Health check: http://localhost:8080/health
Swagger UI: http://localhost:8080/swagger/index.html
Default users for testing:
CS User: cs@durianpay.com / password123
Operation User: operation@durianpay.com / password123
```

#### 3. Frontend Setup (New Terminal)

```bash
cd frontend

# Install Node.js dependencies
npm install

# Start development server
npm run dev
# OR use Make
make dev
```

The frontend will start on `http://localhost:3000`

**Expected output:**

```
  VITE v4.5.0  ready in 1234 ms

  ➜  Local:   http://localhost:3000/
  ➜  Network: use --host to expose
  ➜  press h to show help
```

#### 4. Access the Application

Navigate to `http://localhost:3000` and use these demo credentials:

**Customer Support User:**

- Email: `cs@durianpay.com`
- Password: `password123`
- Permissions: Read-only access

**Operations User:**

- Email: `operation@durianpay.com`
- Password: `password123`
- Permissions: Read access + Payment review

## 💾 Test Data Setup

The application automatically seeds sample data on startup for immediate testing:

**Sample Payment Data:**

- **50 realistic payments** with Indonesian merchant names
- **Mixed statuses**: Completed (60%), Processing (25%), Failed (15%)
- **Various amounts**: Range from IDR 50,000 to IDR 2,000,000
- **Review states**: Mix of reviewed and unreviewed payments
- **Realistic timestamps**: Spread across recent dates

**Generated Merchants Include:**

- Tokopedia, Shopee, Blibli, Bukalapak
- Grab, Gojek, Traveloka, Tiket.com
- And many more Indonesian e-commerce platforms

**Data Characteristics:**

- Payment IDs follow pattern: `PAY_0001`, `PAY_0002`, etc.
- Amounts use realistic Indonesian currency values
- Dates span the last 30 days for testing pagination and sorting
- Review data includes reviewer information and timestamps

### Option 3: Docker Setup (Production-like)

```bash
# Build and start all services
docker-compose up --build

# Or use Make command
make docker-up
```

Access the application at `http://localhost:3000`

## 🔍 Verification & Testing

### Quick Health Check

After starting both servers, verify they're running:

```bash
# Check backend health
curl http://localhost:8080/health
# Expected: {"status":"ok","message":"Durianpay Dashboard API is running"}

# Check frontend
curl http://localhost:3000
# Expected: HTML content
```

### Test the API

**Interactive API Documentation (Swagger UI):**

- Open browser: `http://localhost:8080/swagger/index.html`
- Try all endpoints directly from the browser
- View request/response schemas
- Authenticate with Bearer token

**Manual API Testing:**

```bash
# Test login endpoint
curl -X POST http://localhost:8080/dashboard/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cs@durianpay.com","password":"password123"}'

# Expected response with JWT token

# Test payments endpoint (replace YOUR_JWT_TOKEN)
curl -X GET "http://localhost:8080/dashboard/v1/payments?limit=5" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## 🐛 Troubleshooting

### Common Issues & Solutions

**Backend Issues:**

1. **Port 8080 already in use:**

```bash
# Kill process using port 8080
lsof -ti:8080 | xargs kill -9
```

2. **Go dependency issues:**

```bash
cd backend
go clean -modcache
go mod download
go mod tidy
```

3. **Permission denied errors:**

```bash
# Ensure you have write permissions in the project directory
chmod -R 755 durianpay-dashboard/
```

**Frontend Issues:**

1. **Port 3000 already in use:**

```bash
# Kill process using port 3000
lsof -ti:3000 | xargs kill -9
```

2. **Node modules issues:**

```bash
cd frontend
rm -rf node_modules package-lock.json
npm install
```

3. **CORS errors:**
   - Ensure backend is running on port 8080
   - Check `.env` file has correct `VITE_API_BASE_URL`

**Docker Issues:**

1. **Port conflicts:**

```bash
docker-compose down
docker-compose up --build
```

2. **Image build failures:**

```bash
docker system prune -f
docker-compose build --no-cache
```

## 📖 Detailed Setup Instructions

### Backend Development

#### Environment Configuration

Copy and customize the environment configuration:

```bash
cd backend
cp .env.example .env
# Edit .env with your preferred settings
```

**Key Environment Variables:**

- `JWT_SECRET`: **IMPORTANT** - Change in production (use `openssl rand -base64 32`)
- `PORT`: Server port (default: 8080)
- `GIN_MODE`: Framework mode (`debug`, `release`, `test`)

See `.env.example` for all available configuration options.

#### Available Make Commands

```bash
# Development
make run                 # Start the server
make dev                # Start with auto-reload (requires air)
make build              # Build binary
make test               # Run tests
make test-verbose       # Run tests with verbose output
make coverage           # Generate test coverage report

# Code Quality
make fmt                # Format Go code
make lint               # Run linter (requires golangci-lint)
make install-tools      # Install development tools

# Utilities
make clean              # Clean build artifacts
make health             # Check server health
```

#### Running Tests

```bash
# Run all tests
cd backend
make test

# Run tests with coverage
make coverage

# Run specific package tests
go test ./internal/usecase -v
go test ./internal/infrastructure -v
go test ./internal/delivery -v
```

#### Generate Swagger Documentation

```bash
# Install swag tool (one time)
make install-tools

# Generate fresh swagger docs
make swagger

# Generate docs and run server
make run-swagger
```

### Frontend Development

#### Environment Configuration

Copy and customize the environment configuration:

```bash
cd frontend
cp .env.example .env
# Edit .env with your preferred settings
```

**Key Environment Variables:**

- `VITE_API_BASE_URL`: Backend API URL (change for production)
- `NODE_ENV`: Environment mode (`development`, `staging`, `production`)

See `.env.example` for all available configuration options including feature flags, timeouts, and storage settings.

#### Available Make Commands

```bash
# Development
make dev                # Start development server (npm run dev)
make build              # Build for production
make preview            # Preview production build

# Testing
make test               # Run tests
make test-watch         # Run tests in watch mode
make test-coverage      # Run tests with coverage

# Code Quality
make lint               # Run ESLint
make lint-fix           # Fix linting issues
make type-check         # Run TypeScript type checking

# Utilities
make clean              # Clean build artifacts
make setup              # Setup development environment
```

#### Alternative Commands (without Make)

```bash
cd frontend

# Development
npm run dev             # Start development server
npm run build           # Build for production

# Testing
npm test                # Run tests
npm run test:watch      # Run tests in watch mode

# Code Quality
npm run lint            # Run ESLint
npm run lint:fix        # Fix linting issues
```

## 🔧 API Documentation

### Interactive Swagger UI

**🎯 Best way to explore the API:**

- Start the backend server: `cd backend && make run`
- Open browser: **http://localhost:8080/swagger/index.html**
- Interactive documentation with:
  - **Try it out** buttons for all endpoints
  - Request/response schemas
  - Authentication testing
  - Parameter validation

### Quick API Overview

#### Authentication Endpoints

**POST `/dashboard/v1/auth/login`**

```bash
# Login and get JWT token
curl -X POST http://localhost:8080/dashboard/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cs@durianpay.com","password":"password123"}'

# Response: {"token":"...", "role":"cs"}
```

#### Payment Endpoints

**GET `/dashboard/v1/payments`** (Protected)

```bash
# Get payments with filtering and pagination
curl -X GET "http://localhost:8080/dashboard/v1/payments?status=completed&limit=5" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**PUT `/dashboard/v1/payment/:id/review`** (Operation role only)

```bash
# Review a payment
curl -X PUT http://localhost:8080/dashboard/v1/payment/PAY_0001/review \
  -H "Authorization: Bearer OPERATION_JWT_TOKEN"
```

### Documentation Files

- **Interactive Swagger UI**: http://localhost:8080/swagger/index.html (when server running)
- **OpenAPI v3 Spec**: [`openapi.yaml`](./openapi.yaml)
- **Swagger JSON**: [`backend/docs/swagger.json`](./backend/docs/swagger.json)

### Authentication in Swagger UI

1. Click **"Authorize"** button in Swagger UI
2. Enter: `Bearer YOUR_JWT_TOKEN`
3. Test protected endpoints directly

## 🧪 Testing

### Backend Tests

```bash
cd backend

# Run all tests
make test

# Run specific package tests with coverage
go test ./internal/usecase -v -cover
go test ./internal/infrastructure -v -cover
go test ./internal/delivery -v -cover

# Generate comprehensive coverage report
make coverage
```

### Frontend Tests

```bash
cd frontend

# Run all tests
make test

# Run tests in watch mode
make test-watch

# Generate coverage report
make test-coverage
```

## 🐳 Docker Support

### Using Docker Compose (Recommended)

```bash
# Build and start all services
docker-compose up --build

# Start in background
docker-compose up -d

# Stop services
docker-compose down
```

### Individual Docker Commands

```bash
# Backend
cd backend
docker build -t durianpay-backend .
docker run -p 8080:8080 durianpay-backend

# Frontend
cd frontend
docker build -t durianpay-frontend .
docker run -p 3000:3000 durianpay-frontend
```

## 📁 Project Structure

```
durianpay-dashboard/
├── backend/                 # Go backend application
│   ├── cmd/                # Application entry points
│   │   └── main.go        # Main server application
│   ├── internal/           # Private application code
│   │   ├── domain/        # Business entities and rules
│   │   ├── usecase/       # Application business logic
│   │   ├── infrastructure/ # Data access layer
│   │   └── delivery/      # HTTP handlers and middleware
│   ├── docs/              # Swagger documentation
│   ├── test/              # Test files
│   ├── Makefile          # Build and development commands
│   └── go.mod            # Go module definition
├── frontend/               # Vue.js frontend application
│   ├── src/
│   │   ├── components/    # Reusable UI components
│   │   ├── views/         # Page components
│   │   ├── services/      # API communication services
│   │   ├── stores/        # Pinia state management
│   │   ├── router/        # Vue Router configuration
│   │   ├── types/         # TypeScript type definitions
│   │   ├── utils/         # Common utilities
│   │   └── styles/        # Native CSS styles
│   ├── public/            # Static assets
│   ├── Makefile          # Build and development commands
│   └── package.json      # Node.js dependencies
├── docs/                  # Additional documentation
├── openapi.yaml          # API specification
├── README.md             # This file
└── docker-compose.yml    # Docker composition
```

## 🎯 Design Decisions & Trade-offs

### Backend Architecture

- **Clean Architecture**: Ensures maintainability and testability
- **In-memory Storage**: Fast development, easily replaceable with database
- **JWT Authentication**: Stateless, scalable authentication mechanism
- **Gin Framework**: Fast HTTP router with middleware support

### Frontend Architecture

- **Vue.js + TypeScript**: Reactive framework with composition API
- **Pinia**: Modern state management with excellent DevTools
- **Native CSS**: Clean design system with CSS custom properties
- **Vite**: Fast build tool with hot module replacement

### Security Considerations

- JWT tokens with expiration
- Password hashing with bcrypt
- CORS configuration
- Input validation and sanitization
- Protected routes with middleware

## 🐛 Troubleshooting

### Common Issues

**Backend won't start:**

```bash
# Check if port 8080 is available
lsof -i :8080

# Kill process using the port
kill -9 <PID>
```

**Frontend build issues:**

```bash
# Clear npm cache
npm cache clean --force

# Delete node_modules and reinstall
rm -rf node_modules
npm install
```

**CORS errors:**
Ensure the frontend is configured to use the correct backend URL in the `.env` file.

**Authentication issues:**
Check that JWT_SECRET is properly set in backend environment variables.

## 📞 Support

For questions or issues:

- Email: adrianmilano.id@gmail.com

---
