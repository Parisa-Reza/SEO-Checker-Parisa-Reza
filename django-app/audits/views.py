import os

import requests
from django.contrib import messages
from django.http import HttpResponse
from django.shortcuts import redirect, render
from django.template.exceptions import TemplateDoesNotExist
from django.utils import timezone

from .models import Audit, AuditResult, Recommendation, Website


GO_SERVICE_URL = os.getenv("GO_SERVICE_URL", "http://localhost:8080/audit")


def render_view_or_placeholder(request, template_name, context=None):
    """Render a Django template when it exists; otherwise return a simple placeholder response."""
    try:
        return render(request, template_name, context or {})
    except TemplateDoesNotExist:
        return HttpResponse(f"Placeholder view for {template_name}")


def home_view(request):
    """Render the homepage with a simple audit form."""
    return render_view_or_placeholder(request, "audits/home.html", {"title": "SEO Audit Tool"})


def submit_audit_view(request):
    """Send a URL to the Go SEO service and redirect to the loading page."""
    if request.method != "POST":
        return redirect("home")

    url = request.POST.get("url", "").strip()
    if not url:
        messages.error(request, "Please enter a valid website URL.")
        return redirect("home")

    request.session["pending_url"] = url
    return redirect("loading")


def loading_view(request):
    """Show a loading page while the audit is being processed."""
    pending_url = request.session.get("pending_url")
    if not pending_url:
        return redirect("home")

    return render_view_or_placeholder(request, "audits/loading.html", {"url": pending_url})


def results_view(request):
    """Call the Go service, store the result, and render the results page."""
    pending_url = request.session.get("pending_url")
    if not pending_url:
        return redirect("home")

    try:
        response = requests.post(
            GO_SERVICE_URL,
            json={"url": pending_url},
            timeout=60,
        )
        response.raise_for_status()
        payload = response.json()
    except requests.RequestException as exc:
        messages.error(request, f"The audit service could not be reached: {exc}")
        return redirect("home")

    if not payload.get("success", False):
        messages.error(request, payload.get("error", "The audit could not be completed."))
        return redirect("home")

    website, _ = Website.objects.get_or_create(url=pending_url)
    audit = Audit.objects.create(
        website=website,
        audit_timestamp=timezone.now(),
        seo_score=payload.get("seo_score", 0),
        status="completed",
        source_url=pending_url,
        response_status_code=200,
        raw_response=payload,
    )

    for item in payload.get("results", []):
        audit_result = AuditResult.objects.create(
            audit=audit,
            category=item.get("category", "general"),
            check_name=item.get("check_name", "unknown"),
            status=item.get("status", "warning"),
            severity=item.get("severity", ""),
            message=item.get("message", "No message provided"),
            element=item.get("element", ""),
            location=item.get("location", ""),
            score_value=item.get("score_value"),
            details=item.get("details", {}),
        )
        for recommendation in item.get("recommendations", []):
            Recommendation.objects.create(
                audit_result=audit_result,
                recommendation_text=recommendation,
                priority="medium",
            )

    request.session.pop("pending_url", None)
    return render_view_or_placeholder(
        request,
        "audits/results.html",
        {
            "audit": audit,
            "results": audit.results.all(),
            "summary": payload.get("summary", {}),
            "warnings": payload.get("warnings", []),
            "recommendations": payload.get("recommendations", []),
        },
    )


def history_view(request):
    """Show the most recent audit history."""
    audits = Audit.objects.select_related("website").order_by("-audit_timestamp")[:10]
    return render_view_or_placeholder(request, "audits/history.html", {"audits": audits})
