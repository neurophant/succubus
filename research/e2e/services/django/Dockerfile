# SPDX-License-Identifier: MIT
# The catalogue on Django: the base of Python, the framework by its pins, the project package and the application
# copied in, served by gunicorn on every interface of the container.
FROM python:3.14.11-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir --requirement requirements.txt
COPY project project
COPY catalog catalog
EXPOSE 8080
CMD ["gunicorn", "--bind", "0.0.0.0:8080", "project.wsgi"]
