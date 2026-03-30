#!/bin/bash

# Khởi chạy FastAPI ở background (cổng 5000)
# Giả sử file chính của bạn là main.py và đối tượng FastAPI là app
uvicorn main:app --host 0.0.0.0 --port 5000 &

# Khởi chạy Celery Worker ở foreground
python -m celery -A tasks worker --loglevel=info --concurrency=2 -P solo