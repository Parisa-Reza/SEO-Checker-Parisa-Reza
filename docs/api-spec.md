# SEO Audit API Specification

This document defines the contract between the Django backend and the Go SEO analysis service.

## Base URL

- Development: `http://localhost:8080`

## Endpoint

### POST /audit

Analyze a public website URL and return SEO audit results.

### Request

#### Content-Type

`application/json`

#### Request Body

```json
{
  "url": "https://example.com"
}
```

#### Request Fields

| Field | Type | Required | Description |
|------|------|----------|-------------|
| url | string | Yes | Publicly accessible website URL to analyze |

### Validation Rules

- The `url` field is required.
- The `url` must be a valid absolute URL.
- The URL must use `http` or `https`.
- The URL must not be empty or whitespace.
- The service should reject malformed or non-public URLs gracefully.

### Success Response

#### Status Code

`200 OK`

#### Response Body

```json
{
  "success": true,
  "url": "https://example.com",
  "seo_score": 78,
  "summary": {
    "pass": 5,
    "warning": 3,
    "fail": 1
  },
  "results": [
    {
      "category": "title",
      "check_name": "page_title",
      "status": "pass",
      "message": "Page title is present and descriptive.",
      "element": "<title>",
      "location": "head",
      "recommendations": []
    },
    {
      "category": "meta",
      "check_name": "meta_description",
      "status": "warning",
      "message": "Meta description is missing or too short.",
      "element": "meta[name=description]",
      "location": "head",
      "recommendations": [
        "Add a clear meta description that describes the page content."
      ]
    }
  ],
  "warnings": [
    "Meta description is missing."
  ],
  "recommendations": [
    "Add a stronger meta description for better SEO clarity."
  ]
}
```

### Response Fields

| Field | Type | Description |
|------|------|-------------|
| success | boolean | Indicates whether the audit completed successfully |
| url | string | The analyzed URL |
| seo_score | integer | Overall SEO score from 0 to 100 |
| summary | object | Count of pass, warning, and fail results |
| results | array | Detailed list of SEO checks |
| warnings | array | List of warning messages |
| recommendations | array | List of improvement suggestions |

### Error Responses

#### 400 Bad Request

Returned when the request body is invalid or missing required fields.

```json
{
  "success": false,
  "error": "Invalid request payload",
  "details": [
    "Field 'url' is required"
  ]
}
```

#### 422 Unprocessable Entity

Returned when the URL format is invalid.

```json
{
  "success": false,
  "error": "Validation failed",
  "details": [
    "The provided URL is not valid"
  ]
}
```

#### 500 Internal Server Error

Returned when the analysis service fails unexpectedly.

```json
{
  "success": false,
  "error": "Internal server error"
}
```

### Notes for Implementation

- The Go service should return JSON only.
- The Go service should not render HTML.
- The Go service should not connect to PostgreSQL.
- Django should call this endpoint and process the JSON response.
- The response structure should be stable enough for Django templates and database storage.
