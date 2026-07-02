#  System Architecture
```
Browser
│
▼
Django Web Application
│
│ HTTP Request
▼
Go SEO Service
│
│
▼
Crawler
│
▼
Website HTML
│
▼
SEO Analysis
│
▼
JSON Response
│
▼
Django
│
▼
PostgreSQL
│
▼
Browser Results Page

```

# Component Responsibilities

## Django

Responsible for:

- User Interface
- Form submission
- Calling the Go SEO service
- Saving audit results
- Rendering reports
- Managing audit history

---

## Go Service

Responsible for:

- Crawling websites
- Parsing HTML
- Running SEO checks
- Calculating SEO score
- Returning structured JSON results

---

## PostgreSQL

Stores:

- Websites
- Audit history
- Individual audit results
- Recommendations

---

## Crawler

The crawler downloads the webpage and extracts:

- HTML
- Metadata
- Headings
- Images
- Links
- Structured Data

The extracted content is then analyzed by multiple SEO check modules.


