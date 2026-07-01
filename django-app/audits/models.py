from django.core.validators import MaxValueValidator, MinValueValidator
from django.db import models
from django.utils import timezone


class Website(models.Model):
    """Represents a website that has been or will be audited."""

    url = models.URLField(max_length=500, unique=True, db_index=True)
    host = models.CharField(max_length=255, blank=True, db_index=True)
    created_at = models.DateTimeField(default=timezone.now, db_index=True)

    class Meta:
        ordering = ["-created_at"]
        verbose_name = "Website"
        verbose_name_plural = "Websites"

    def __str__(self):
        return self.url


class Audit(models.Model):
    """Stores one SEO audit run for a website."""

    class Status(models.TextChoices):
        PENDING = "pending", "Pending"
        COMPLETED = "completed", "Completed"
        FAILED = "failed", "Failed"

    website = models.ForeignKey(Website, related_name="audits", on_delete=models.CASCADE)
    audit_timestamp = models.DateTimeField(default=timezone.now, db_index=True)
    seo_score = models.PositiveSmallIntegerField(
        default=0,
        validators=[MinValueValidator(0), MaxValueValidator(100)],
    )
    status = models.CharField(
        max_length=20,
        choices=Status.choices,
        default=Status.PENDING,
        db_index=True,
    )
    source_url = models.URLField(max_length=500)
    response_status_code = models.PositiveIntegerField(null=True, blank=True)
    raw_response = models.JSONField(default=dict, blank=True)
    created_at = models.DateTimeField(default=timezone.now, db_index=True)

    class Meta:
        ordering = ["-audit_timestamp"]
        indexes = [
            models.Index(fields=["website", "audit_timestamp"]),
            models.Index(fields=["status", "audit_timestamp"]),
        ]

    def __str__(self):
        return f"{self.website.url} - {self.audit_timestamp:%Y-%m-%d %H:%M}"


class AuditResult(models.Model):
    """Stores an individual SEO check result within an audit."""

    class Status(models.TextChoices):
        PASS = "pass", "Pass"
        WARNING = "warning", "Warning"
        FAIL = "fail", "Fail"

    audit = models.ForeignKey(Audit, related_name="results", on_delete=models.CASCADE)
    category = models.CharField(max_length=50, db_index=True)
    check_name = models.CharField(max_length=100, db_index=True)
    status = models.CharField(
        max_length=20,
        choices=Status.choices,
        default=Status.WARNING,
        db_index=True,
    )
    severity = models.CharField(max_length=20, blank=True, default="")
    message = models.TextField()
    element = models.CharField(max_length=255, blank=True, default="")
    location = models.CharField(max_length=255, blank=True, default="")
    score_value = models.PositiveSmallIntegerField(
        null=True,
        blank=True,
        validators=[MinValueValidator(0), MaxValueValidator(100)],
    )
    details = models.JSONField(default=dict, blank=True)
    created_at = models.DateTimeField(default=timezone.now, db_index=True)

    class Meta:
        ordering = ["audit", "category", "check_name"]
        indexes = [
            models.Index(fields=["audit", "status"]),
            models.Index(fields=["category", "status"]),
        ]

    def __str__(self):
        return f"{self.audit_id}: {self.check_name}"


class Recommendation(models.Model):
    """Stores actionable recommendations for a specific audit result."""

    class Priority(models.TextChoices):
        LOW = "low", "Low"
        MEDIUM = "medium", "Medium"
        HIGH = "high", "High"

    audit_result = models.ForeignKey(
        AuditResult,
        related_name="recommendations",
        on_delete=models.CASCADE,
    )
    recommendation_text = models.TextField()
    priority = models.CharField(
        max_length=20,
        choices=Priority.choices,
        default=Priority.MEDIUM,
        db_index=True,
    )
    created_at = models.DateTimeField(default=timezone.now, db_index=True)

    class Meta:
        ordering = ["priority", "created_at"]
        indexes = [models.Index(fields=["audit_result", "priority"])]

    def __str__(self):
        return self.recommendation_text[:80]
