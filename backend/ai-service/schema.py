from pydantic import BaseModel
from typing import List, Optional
from datetime import datetime

class AIMistakeAnalysis(BaseModel):
    mistake_type: str
    message_id: int
    reason: str # Giải thích tại sao AI coi đó là lỗi

class AIStudentEvaluation(BaseModel):
    student_id: int
    topic_id: int
    mastery_score: float
    summary_comment: str

class AIReportResponse(BaseModel):
    mistake_logs: List[AIMistakeAnalysis]
    evaluation: AIStudentEvaluation