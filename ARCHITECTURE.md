# Architecture Documentation

## Overview

This document describes the architecture and design decisions for the Durianpay Dashboard application.

## System Architecture

```
┌─────────────────┐    HTTP/JSON    ┌─────────────────┐
│                 │    API Calls    │                 │
│   Frontend      │◄──────────────►│    Backend      │
│   (Vue.js/TS)   │                 │    (Go)         │
│                 │                 │                 │
└─────────────────┘                 └─────────────────┘
│                                   │
│                                   │
├── Presentation Layer             ├── Delivery Layer
├── Service Layer                  ├── Use Case Layer 
├── State Management               ├── Domain Layer
└── Utils Layer                    └── Infrastructure Layer
```

## Backend Architecture (Clean Architecture)

### Domain Layer (`internal/domain`)
- **Purpose**: Core business entities and rules
- **Components**:
  - `User`: User entity with roles and validation
  - `Payment`: Payment entity with status management
  - `Repository Interfaces`: Abstract data access contracts

**Key Files**:
- `user.go`: User domain model and validation
- `payment.go`: Payment domain model and business rules

### Use Case Layer (`internal/usecase`)
- **Purpose**: Application-specific business logic
- **Components**:
  - `AuthUsecase`: Authentication and authorization logic
  - `PaymentUsecase`: Payment management operations

**Key Features**:
- JWT token generation and validation
- Role-based access control enforcement
- Payment filtering and pagination logic


### Infrastructure Layer (`internal/infrastructure`)
- **Purpose**: External concerns (data storage, APIs)
- **Components**:
  - `MemoryUserRepository`: In-memory user storage
  - `MemoryPaymentRepository`: In-memory payment storage with seed data

**Design Decisions**:
- In-memory storage for simplicity and quick setup
- Easily replaceable with database implementations
- Pre-seeded with realistic test data


### Delivery Layer (`internal/delivery/http`)
- **Purpose**: HTTP transport layer
- **Components**:
  - `AuthHandler`: Authentication endpoints
  - `PaymentHandler`: Payment management endpoints
  - `Router`: Route configuration and middleware setup

**Features**:
- RESTful API design
- JWT middleware for protected routes
- Role-based route protection
- CORS configuration
- Error handling and response formatting


## Frontend Architecture (Layered Architecture)

### Presentation Layer (`src/views`, `src/components`)
- **Purpose**: User interface and user interaction
- **Components**:
  - `LoginView`: Authentication interface with Vue Composition API
  - `DashboardView`: Main application interface
  - `ProtectedRoute`: Route protection component

**Key Features**:
- Native Design CSS
- Form validation with Vue reactive forms
- Role-based UI rendering with computed properties
- Loading states and error handling


### Service Layer (`src/services`)
- **Purpose**: External API communication
- **Components**:
  - `ApiService`: HTTP client with interceptors
  - Request/response transformation
  - Error handling and token management

**Features**:
- HTTP client with interceptors
- Automatic token injection
- Response interceptors for error handling
- Configurable base URLs


### State Management (`src/stores`)
- **Purpose**: Application state management
- **Components**:
  - `AuthStore`: Authentication state and actions with Pinia
  - `NotificationStore`: Toast notification management

**Design Decisions**:
- Pinia for global state management (Vue 3 recommended)
- Reactive state with Vue's composition API
- Persistent auth state with localStorage integration


### Utils Layer (`src/utils`)
- **Purpose**: Common utilities and helpers
- **Components**:
  - Currency and date formatting
  - Status color mapping
  - Pagination utilities
  - Debouncing and local storage helpers

## Data Flow

### Authentication Flow
```
1. User submits credentials → LoginPage
2. AuthContext → ApiService → POST /auth/login
3. Backend validates → JWT token response
4. Token stored in localStorage + Context
5. Subsequent requests include Bearer token
6. Backend middleware validates token
```

### Payment Management Flow
```
1. User interacts with filters → DashboardPage
2. React Query → ApiService → GET /payments
3. Backend applies filters, pagination, sorting
4. Response with payments + summary data
5. UI updates with new data
6. Cache management via React Query
```

### Payment Review Flow (Operations Only)
```
1. Operations user clicks review → DashboardPage
2. Role check in UI → ApiService → PUT /payment/:id/review
3. Backend validates operation role + updates payment
4. Success response → UI feedback + data refetch
```

## Security Architecture

### Authentication & Authorization
- **JWT Tokens**: Stateless authentication
- **Role-Based Access Control**: CS (read-only) vs Operations (read + review)
- **Password Hashing**: bcrypt for secure password storage
- **Token Expiration**: Configurable token lifetime

### API Security
- **Protected Routes**: JWT middleware on sensitive endpoints
- **Role Validation**: Method-level role checking
- **CORS Configuration**: Controlled cross-origin requests
- **Input Validation**: Request body validation with Go structs

### Frontend Security
- **Protected Routes**: Authentication guards
- **Token Storage**: Secure localStorage handling
- **Role-Based Rendering**: UI elements based on user role
- **XSS Prevention**: Vue built-in XSS protection

## Scalability Considerations

### Backend Scalability
- **Stateless Design**: No server-side sessions (JWT-based)
- **Repository Pattern**: Easy database integration
- **Modular Architecture**: Independent layer scaling
- **Horizontal Scaling**: Stateless servers can be load-balanced

### Frontend Scalability
- **Component Architecture**: Reusable, composable components
- **Code Splitting**: Lazy loading with Vue Router
- **State Management**: Efficient caching with Pinia Vue
- **Build Optimization**: Tree shaking and minification

## Testing Strategy

### Backend Testing 
- **Entry Point Tests**: Main application and utilities
- **Unit Tests**: Domain logic and use cases 
- **Integration Tests**: HTTP handlers and middleware
- **Repository Tests**: Data access layer testing
- **Domain Tests**: Business entities and rules
- **Mock Testing**: External dependencies isolation
- **Edge Case Testing**: Error scenarios, boundary conditions, JWT validation
- **Comprehensive Test Scenarios**:
  - Environment variable configuration and edge cases
  - Router setup, CORS middleware, and route registration
  - Authentication middleware chains and role-based access
  - Expired JWT tokens and different signing secrets
  - Repository failure scenarios (GetAll, GetSummary, Count, Update errors)
  - Case-sensitive authentication and empty parameter handling
  - Pagination beyond available data and partial page results

### Frontend Testing
- **Component Tests**: Vue Testing Library with comprehensive interaction testing
- **Store Tests**: Pinia store testing with all state transitions
- **Service Tests**: Complete HTTP client testing with error scenarios
- **Integration Tests**: User interaction flows and role-based UI testing
- **Edge Case Testing**: Network failures, malformed responses, auth persistence

## Conclusion

The architecture follows established patterns and best practices:
- **Clean Architecture** for backend maintainability
- **Layered Architecture** for frontend organization  
- **Security-first** approach with proper authentication
- **Scalable design** ready for production deployment
- **Test Coverage** ensuring code quality and reliability

This foundation provides a solid base for future enhancements while maintaining code quality and developer productivity.