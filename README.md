# SEO Audit Tool

A web-based SEO Audit Tool built using **Vibe Coding** with AI-assisted development. The application analyzes publicly accessible websites and generates an SEO audit report highlighting issues, affected elements, and actionable recommendations.

This project was developed as part of an internship assignment with a strong emphasis on **Prompt Engineering** and **AI-assisted software development** rather than manual coding.

---

## Live Link
> https://seo-checker-parisa-reza-django-app.onrender.com/

##  Deployment Note

This project is deployed on **Render's free tier** using separate services for the Django application, Go SEO service, and PostgreSQL database.

Free-tier Render services automatically **spin down after a period of inactivity**. The first request after inactivity may take **30–90 seconds** while the service wakes up. During this time, the application may temporarily display a **502 Bad Gateway** or a loading page. Once the services are awake, subsequent requests work normally.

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
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 18-56-58" src="https://github.com/user-attachments/assets/cad6418b-1b79-405d-bcd0-689a06336266" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 18-21-02" src="https://github.com/user-attachments/assets/ec213201-c7c8-49a5-9bca-7bfe0e118c5a" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 18-57-07" src="https://github.com/user-attachments/assets/f24d9c97-58c4-4809-b49c-43646f407d2e" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 18-57-13" src="https://github.com/user-attachments/assets/ae67d7e6-d789-4fcf-8bfa-3977c3a3bd3a" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 18-57-23" src="https://github.com/user-attachments/assets/2359580d-b1ec-41b2-a3f3-2b2503bd68b5" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 18-58-34" src="https://github.com/user-attachments/assets/7ccb2e96-1afc-467a-9d4b-389818c33ea7" />
<img width="1920" height="1080" alt="Screenshot from 2026-07-02 19-01-18" src="https://github.com/user-attachments/assets/86401d80-d48b-4d3a-8b9a-49877327d79d" />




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
