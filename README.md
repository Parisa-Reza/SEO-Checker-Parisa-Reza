# SEO Audit Tool

A web-based SEO Audit Tool built using **Vibe Coding** with AI-assisted development. The application analyzes publicly accessible websites and generates an SEO audit report highlighting issues, affected elements, and actionable recommendations.

This project was developed as part of an internship assignment with a strong emphasis on **Prompt Engineering** and **AI-assisted software development** rather than manual coding.

---

## Live Link
> https://seo-checker-parisa-reza-django-app.onrender.com/

## Main Objective

The primary objective of this project is to demonstrate an effective **Vibe Coding workflow** by building a functional SEO auditing application using AI-powered development tools.

The focus of this assignment is:

- Prompt Engineering
- AI-assisted software development
- Rapid prototyping
- Clean project organization
- Building a usable end-to-end application

The application itself is the result of an iterative prompt-driven development process.

---
## Quick Preview
<img width="1143" height="396" alt="Capture3" src="https://github.com/user-attachments/assets/6d01e6d2-d9f0-4e44-bb03-a1ccbfe8098a" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 16-17-50" src="https://github.com/user-attachments/assets/92ae36f9-6176-4330-9a63-1978c03c1059" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 18-21-02" src="https://github.com/user-attachments/assets/0da62ed2-4779-46fe-96f0-5b2b32506473" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 16-18-05" src="https://github.com/user-attachments/assets/87d9bc83-e013-4227-ac9f-1af1f84bff47" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 16-18-12" src="https://github.com/user-attachments/assets/fd335f84-08d3-423f-b924-747f22c0ec53" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 16-18-21" src="https://github.com/user-attachments/assets/9c5910e0-7400-497c-994c-2db1f6951a5e" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 16-18-26" src="https://github.com/user-attachments/assets/40a3b117-2622-4650-a0a6-c52151e9d05f" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 16-18-37" src="https://github.com/user-attachments/assets/c272d389-24e9-44c6-944e-301a9f6f8d63" />


---

## Demo Video

> [Live prototype demo video](<https://www.dropbox.com/scl/fi/4q65ltq035g372b91h626/2026-07-02-02-11-21.mp4?rlkey=z74zov7uu79nveclsldu0r584&st=27z14uen&dl=0>)
---

## Features

The application currently performs SEO analysis for publicly accessible websites. Checks include:

-  Page Title
-  Meta Description
-  Heading Hierarchy (H1-H6)
-  Canonical URL
-  Robots Meta Tag
-  Open Graph Metadata
-  Twitter Card Metadata
-  Structured Data (Schema.org)
-  Image Alt Attributes
-  Internal Links
-  External Links
-  Accessibility Checks
-  Lighthouse-inspired SEO Best Practices

Each audit provides:

- Pass / Warning / Fail indicators
- Severity level
- Affected HTML element
- Location
- Description
- Recommendations for improvement

---



## Technology Stack

| Layer | Technology |
| --- | --- |
| Frontend | HTML, Bootstrap 5, Django Templates |
| Backend | Django, Python |
| SEO Analysis Service | Go (Golang) |
| Web Crawling & Browser Automation | Playwright for Go, Playwright Chromium |
| Database | PostgreSQL |
| HTTP Communication | REST API, JSON |
| Code Quality | Ruff |
| Environment Configuration | .env files |
| Deployment | Render,Gunicorn |

---

## System Architecture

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

---

## Component Responsibilities

### Django

Responsible for:

- User Interface
- Form submission
- Calling the Go SEO service
- Saving audit results
- Rendering reports
- Managing audit history

---

### Go Service

Responsible for:

- Crawling websites
- Parsing HTML
- Running SEO checks
- Calculating SEO score
- Returning structured JSON results

---

### PostgreSQL

Stores:

- Websites
- Audit history
- Individual audit results
- Recommendations

---

### Crawler

The crawler downloads the webpage and extracts:

- HTML
- Metadata
- Headings
- Images
- Links
- Structured Data

The extracted content is then analyzed by multiple SEO check modules.

---



## Local Setup

### 1. Clone Repository

```bash
git clone https://github.com/Parisa-Reza/SEO-Checker-Parisa-Reza
cd SEO-Checker-Parisa-Reza
```

---

### 2. Configure Environment Variables

Configure the .env file

```
cp .env.example .env 
```

---

### 3. Start PostgreSQL

```bash
docker compose up -d
```

---

### 4. Run Django

```bash
cd django-app

python -m venv .venv

source .venv/bin/activate

pip install -r requirements.txt

python manage.py migrate

python manage.py runserver 0.0.0.0:8000
```

---

### 5. Run Go Service

Open another terminal.

```bash
cd go-service

go mod download

go run .
```

The Go service runs on:

```
http://localhost:8080
```

---

### 6. Open the Application

Visit

```
http://127.0.0.1:8000
```

Enter any publicly accessible website URL to generate an SEO audit.

---

## API Communication

Django communicates with the Go service using a REST API.

Example request:

```
POST /audit
```

```json
{
  "url": "https://w3engineers.com/"
}
```

The Go service returns structured JSON containing:

- SEO Score
- Summary
- Individual Checks
- Recommendations

Django stores the results in PostgreSQL and renders the report.

---

## Prompt Engineering

This project was intentionally developed using an iterative AI-assisted workflow.

The complete prompt history used throughout development is included in:

```
prompts.txt
```

As required by the assignment, this file contains **only the prompts** written during development and does not include AI responses or generated code.


---

## License

This project was developed for educational purposes assigned by W3 Engineers Ltd.
