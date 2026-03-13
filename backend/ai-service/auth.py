from fastapi import Header

async def verify_internal_key(x_internal_service_key: str = Header(...)):
    if x_internal_service_key != INTERNAL_SERVICE_KEY:
        raise HTTPException(status_code=403, detail="Forbidden")