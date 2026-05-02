from fastapi import FastAPI
from contextlib import asynccontextmanager
import asyncio

from routers import chat, report
from math_middleware import NeuralSymbolicMiddleware
from services.ai_logic import get_ocr_reader, preload_llm, preload_embedded_models


@asynccontextmanager
async def lifespan(app: FastAPI):
    # --- STARTUP ---
    # print("Loading OCR model...")

    # chạy OCR load ở thread riêng (tránh block)
    # await asyncio.to_thread(get_ocr_reader)

    # print("OCR ready")

    try:
        await preload_llm()
    except Exception as e:
        print(f"LLM preload failed: {e}")

    try:
        await preload_embedded_models()
    except Exception as e:
        print(f"Embedding preload failed: {e}")

    yield

    # --- SHUTDOWN ---
    print("App shutting down...")


app = FastAPI(
    title="EduAI API Service",
    description="Microservice xử lý AI cho hệ thống học tập",
    version="2.0.0",
    lifespan=lifespan
)

app.add_middleware(NeuralSymbolicMiddleware)
app.include_router(chat.router)
# app.include_router(report.router)


@app.get("/health")
async def health_check():
    return {"status": "running", "ai_engine": "ollama"}