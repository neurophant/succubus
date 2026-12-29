# SPDX-License-Identifier: MIT
# The catalogue on FastAPI: the base of Python, the framework by its pins, the application
# copied in, served by uvicorn on every interface of the container.
FROM python:3.14.11-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir --requirement requirements.txt
COPY app.py .
EXPOSE 8080
CMD ["uvicorn", "app:app", "--host", "0.0.0.0", "--port", "8080"]
