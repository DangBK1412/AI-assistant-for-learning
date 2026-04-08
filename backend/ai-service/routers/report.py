from fastapi import APIRouter, HTTPException
from pydantic import BaseModel
import json

router = APIRouter(prefix="/v1/report", tags=["Report"])

class ReportAnalyzeRequest(BaseModel):
    chat_session: dict