from fastapi import FastAPI
from routers import chat, report

app = FastAPI(
    title="EduAI API Service",
    description="Microservice xử lý AI cho hệ thống học tập",
    version="2.0.0"
)

# Nhúng các Router đã tách
app.include_router(chat.router)
app.include_router(report.router)

@app.get("/health")
async def health_check():
    return {"status": "running", "ai_engine": "ollama"}