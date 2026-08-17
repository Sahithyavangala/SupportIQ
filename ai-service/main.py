"""
Mock AI/ML inference service for SupportIQ.

Stands in for a real classification/LLM model. It takes a ticket's title
and description and returns a category, priority, sentiment, a short
summary, and a confidence score using simple keyword heuristics. Go's
ticket pipeline talks to this over HTTP exactly the way it would talk to
a real model server, so swapping this out later (a fine-tuned model, or
an LLM prompt) doesn't require touching the Go side.
"""
from fastapi import FastAPI
from pydantic import BaseModel

app = FastAPI(title="SupportIQ AI Service")

CATEGORY_KEYWORDS = {
    "payment": ["payment", "charge", "billing", "invoice", "refund", "card", "subscription"],
    "auth": ["login", "password", "signin", "sign in", "authentication", "locked out", "2fa"],
    "bug": ["error", "crash", "broken", "bug", "not working", "fails", "exception"],
    "performance": ["slow", "lag", "timeout", "performance", "loading"],
    "account": ["account", "profile", "delete my", "email address"],
}

URGENT_WORDS = ["urgent", "immediately", "asap", "critical", "down", "can't access", "losing money"]
NEGATIVE_WORDS = ["angry", "frustrated", "terrible", "worst", "unacceptable", "furious", "disappointed"]


class PredictRequest(BaseModel):
    title: str
    description: str


class PredictResponse(BaseModel):
    category: str
    priority: str
    sentiment: str
    summary: str
    confidence: float


def classify_category(text: str) -> str:
    for category, keywords in CATEGORY_KEYWORDS.items():
        if any(kw in text for kw in keywords):
            return category
    return "general"


def classify_priority(text: str, sentiment: str) -> str:
    if any(w in text for w in URGENT_WORDS):
        return "urgent"
    if sentiment == "negative":
        return "high"
    return "medium"


def classify_sentiment(text: str) -> str:
    if any(w in text for w in NEGATIVE_WORDS) or "!!!" in text:
        return "negative"
    if any(w in text for w in ["thank", "great", "love", "appreciate"]):
        return "positive"
    return "neutral"


def summarize(title: str, description: str) -> str:
    snippet = description.strip().replace("\n", " ")
    if len(snippet) > 140:
        snippet = snippet[:137].rstrip() + "..."
    return f"{title.strip()}: {snippet}" if snippet else title.strip()


@app.get("/health")
def health():
    return {"status": "ok"}


@app.post("/predict", response_model=PredictResponse)
def predict(req: PredictRequest):
    text = f"{req.title} {req.description}".lower()

    sentiment = classify_sentiment(text)
    category = classify_category(text)
    priority = classify_priority(text, sentiment)
    summary = summarize(req.title, req.description)

    matched_signals = sum([
        category != "general",
        priority != "medium",
        sentiment != "neutral",
    ])
    confidence = round(0.70 + matched_signals * 0.08, 2)

    return PredictResponse(
        category=category,
        priority=priority,
        sentiment=sentiment,
        summary=summary,
        confidence=min(confidence, 0.98),
    )
