# Coopres MVP - Simple Frontend Development Guide

## Overview
The Coopres MVP is a resource management API system built in Go. This guide shows how to create a simple Python frontend and test the authentication system using tools like Postman.

## API Endpoints Summary

### Authentication Endpoints
- `POST /auth/login` - User login (returns JWT token)
- `POST /auth/register` - User registration 
- `GET /auth/profile` - Get user profile (requires auth)
- `POST /auth/refresh` - Refresh JWT token

### Resource Management Endpoints
- `GET /api/v1/resources` - List all resources
- `POST /api/v1/resources` - Create new resource (Manager+ role)
- `GET /api/v1/resources/{id}` - Get specific resource
- `PUT /api/v1/resources/{id}` - Update resource (Manager+ role)
- `DELETE /api/v1/resources/{id}` - Delete resource (Admin only)

### User Management Endpoints (Admin only)
- `GET /api/v1/users` - List users
- `POST /api/v1/users` - Create user
- `GET /api/v1/users/{id}` - Get user by ID
- `PUT /api/v1/users/{id}` - Update user
- `DELETE /api/v1/users/{id}` - Deactivate user

## Testing with Postman

### 1. Login Test
```
POST http://localhost:5000/auth/login
Content-Type: application/json

{
  "email": "admin@coopres.local",
  "password": "admin123"
}
```

Copy the `token` from the response for authenticated requests.

### 2. Authenticated Request
```
GET http://localhost:5000/api/v1/resources
Authorization: Bearer YOUR_JWT_TOKEN_HERE
```

### 3. Create Resource (Manager+ role required)
```
POST http://localhost:5000/api/v1/resources
Authorization: Bearer YOUR_JWT_TOKEN_HERE
Content-Type: application/json

{
  "name": "Test Server",
  "type": "compute",
  "capacity": {
    "cpu": 8,
    "memory": 16384,
    "storage": 512000,
    "network": 1000
  },
  "location": "datacenter-1"
}
```

## Simple Python Frontend Example

### Requirements
```bash
pip install requests streamlit pandas
```

### Basic Streamlit App (app.py)
```python
import streamlit as st
import requests
import json

# API Configuration
API_BASE = "http://localhost:5000"

def login(email, password):
    """Login and return JWT token"""
    response = requests.post(f"{API_BASE}/auth/login", 
                           json={"email": email, "password": password})
    if response.status_code == 200:
        return response.json()["token"]
    return None

def get_resources(token):
    """Get list of resources"""
    headers = {"Authorization": f"Bearer {token}"}
    response = requests.get(f"{API_BASE}/api/v1/resources", headers=headers)
    if response.status_code == 200:
        return response.json()["resources"]
    return []

def main():
    st.title("Coopres Resource Manager")
    
    # Login section
    if "token" not in st.session_state:
        st.subheader("Login")
        email = st.text_input("Email", value="admin@coopres.local")
        password = st.text_input("Password", type="password", value="admin123")
        
        if st.button("Login"):
            token = login(email, password)
            if token:
                st.session_state.token = token
                st.success("Login successful!")
                st.rerun()
            else:
                st.error("Login failed")
    else:
        # Main app
        st.subheader("Resources")
        
        if st.button("Refresh Resources"):
            resources = get_resources(st.session_state.token)
            st.session_state.resources = resources
        
        if "resources" in st.session_state:
            if st.session_state.resources:
                for resource in st.session_state.resources:
                    st.write(f"**{resource['name']}** ({resource['type']})")
                    st.write(f"CPU: {resource['capacity']['cpu']}, Memory: {resource['capacity']['memory']}MB")
            else:
                st.info("No resources found")
        
        if st.button("Logout"):
            del st.session_state.token
            st.rerun()

if __name__ == "__main__":
    main()
```

### Run the Frontend
```bash
streamlit run app.py
```

## Key Concepts for Java Developers

### HTTP Client (Python vs Java)
- **Python**: `requests.post()` / `requests.get()`
- **Java**: `HttpClient.send()` or `RestTemplate.postForObject()`

### JSON Handling
- **Python**: `response.json()` / `json.dumps()`
- **Java**: `ObjectMapper.readValue()` / `@JsonProperty`

### Authentication Headers
Both use similar bearer token patterns:
```python
# Python
headers = {"Authorization": f"Bearer {token}"}

# Java
headers.add("Authorization", "Bearer " + token);
```

## Rate Limiting
The API implements rate limiting:
- Admin: 200 requests/minute
- Manager: 100 requests/minute  
- User: 50 requests/minute
- ReadOnly: 25 requests/minute

## Error Handling
All API responses follow this format:
```json
{
  "code": "ERROR_CODE",
  "message": "Human readable message",
  "trace_id": "unique-request-id"
}
```

Common status codes:
- 200: Success
- 400: Validation error
- 401: Authentication required
- 403: Insufficient permissions
- 404: Resource not found
- 429: Rate limit exceeded
- 500: Internal server error