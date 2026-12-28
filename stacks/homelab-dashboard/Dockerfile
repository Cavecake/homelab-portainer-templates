FROM python:3.13-alpine
WORKDIR /app
COPY app.py index.html services.json ./
COPY logos/ ./logos/
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
EXPOSE 8080
USER 10001:10001
CMD ["python", "app.py"]
