from fastapi import APIRouter, HTTPException
from pydantic import BaseModel
import json

router = APIRouter(prefix="/v1/report", tags=["Report"])

class ReportAnalyzeRequest(BaseModel):
    chat_session: dict

# @router.post("/analyze")
# async def analyze_report(req: ReportAnalyzeRequest):
#     messages = [
#         {"role": "system", "content": REPORT_SYSTEM_PROMPT},
#         {"role": "user", "content": f"Phân tích session này: {json.dumps(req.chat_session)}"}
#     ]
    
#     analysis = await call_ai_service(messages, is_json=True)
#     if not analysis:
#         raise HTTPException(status_code=500, detail="AI Analysis Failed")
#     return analysis