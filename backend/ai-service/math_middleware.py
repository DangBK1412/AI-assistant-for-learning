from starlette.middleware.base import BaseHTTPMiddleware

class NeuralSymbolicMiddleware(BaseHTTPMiddleware):
    async def dispatch(self, request, call_next):

        request.state.is_math = False

        content_type = request.headers.get("content-type", "")

        if "image" in content_type:
            request.state.is_math = True

        elif "application/json" in content_type:
            try:
                body = await request.body()
                if b"$" in body or b"\\frac" in body:
                    request.state.is_math = True
            except:
                pass

        response = await call_next(request)
        return response