# 📈 Stock Composite Pricing Service

A production-ready backend service built with **Go** and **Gin** that aggregates real-time stock prices (e.g. Apple & Microsoft) into a **single composite price** using configurable weights.

This project demonstrates clean architecture, third-party API integration, Redis caching, Dockerization, and testability.

---

## 🚀 Features

- RESTful API built with **Gin**
- Real-time stock prices via **Alpha Vantage API**
- **Weighted composite price** calculation
- **Redis caching (30s TTL)** to reduce external API calls
- Provider abstraction for easy mocking & extension
- Docker & docker-compose support
- Unit tests with mock provider

---

## 🏗 Architecture Overview

```text
cmd/server
   └── main.go        (application entry)

internal/
├── handler           (HTTP layer)
├── service           (business logic)
├── provider          (external stock APIs)
├── cache             (Redis)
└── model             (domain models)
