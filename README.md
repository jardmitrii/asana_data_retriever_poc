# Asana API Data Retriever

## About

This is an Asana API client POC/test app that retrieves and saves user and project data.
Functionality:
- Fetch users and projects from Asana
- Implement rate limiting to comply with Asana API restrictions
- Save retrieved data as JSON files

## Requirements

- **Go1.25 or higher**
- **Asana API Personal Access Token**


## Installation

- Clone the repository:
```bash
git clone <repository-url>
```
- Install dependencies:
```bash
go mod tidy
```

## Configuration

Modify the following constants in the code to customize behavior:
- **baseUrl:** Base Asana API URL
- **token:** Asana Access Token - Replace with your token
- **dirToSave:** Directory to save retrieved data
- **rateLimit:** API calls per minute
- **burstLimit:** Simultaneous API calls

## Usage

```bash
go run main.go
```
