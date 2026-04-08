#!/bin/bash

uvicorn main:app --host 0.0.0.0 --port 5000 &

python -m celery -A tasks worker --loglevel=info --concurrency=2 -P solo

# Chờ các tiến trình background (giúp nhận diện tín hiệu dừng tốt hơn)
wait -n