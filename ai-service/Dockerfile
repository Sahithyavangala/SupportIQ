FROM python:3.12-slim
WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY main.py .

EXPOSE 9000
# Shell form so ${PORT} expands at container start: Render assigns its own
# port via $PORT, while local `docker compose` (which doesn't set it) falls
# back to 9000.
CMD sh -c "uvicorn main:app --host 0.0.0.0 --port ${PORT:-9000}"
