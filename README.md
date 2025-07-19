# Coopres MVP: Resource Management System

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](https://opensource.org/licenses/MIT)
[![API Version](https://img.shields.io/badge/API-v1.0.0-orange.svg)](./api/openapi.yaml)

A comprehensive resource management system with allocation scheduling, LLM-powered analysis, and observability features built in Go.

## 🚀 Features

- **Resource Management**: CRUD operations for CPU, memory, storage, and network resources
- **Smart Allocation**: Time-based scheduling with conflict detection and priority management
- **LLM Analysis**: OpenAI-powered system analysis and optimization recommendations
- **Observability**: Prometheus metrics, structured logging, and health checks
- **Validation**: Comprehensive input validation and error handling
- **Single Binary**: Easy deployment with minimal dependencies

## 📋 Table of Contents

- [Quick Start](#quick-start)
- [Installation](#installation)
- [Configuration](#configuration)
- [API Documentation](#api-documentation)
- [Development](#development)
- [Deployment](#deployment)
- [Monitoring](#monitoring)
- [Contributing](#contributing)
- [License](#license)

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- OpenAI API key (optional, for analysis features)

### Run Locally

1. **Clone the repository**
   ```bash
   git clone https://github.com/yourorg/coopres-mvp.git
   cd coopres-mvp
   