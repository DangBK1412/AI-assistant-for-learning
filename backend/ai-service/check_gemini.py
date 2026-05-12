from google import genai
import os
from dotenv import load_dotenv

load_dotenv()

client = genai.Client(api_key=os.getenv("GEMINI_API_KEY"))

def check_models():
    print("--- Đang quét các model Gemini khả dụng (SDK 2026) ---")
    try:
        for model in client.models.list():
            if "generateContent" in model.supported_actions:
                print(f"ID: {model.name} | Display Name: {model.display_name}")
    except Exception as e:
        print(f"Lỗi kết nối: {e}")
        print("Mẹo: Hãy kiểm tra file .env đã có dòng GEMINI_API_KEY=your_key_here chưa.")

if __name__ == "__main__":
    check_models()