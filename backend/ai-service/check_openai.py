import os
from openai import OpenAI
from dotenv import load_dotenv

load_dotenv()

client = OpenAI(api_key=os.getenv("OPENAI_API_KEY"))

def check_openai_models():
    print("--- Đang quét các model OpenAI khả dụng ---")
    try:
        models = client.models.list()
        available_gpt = [m.id for m in models.data if "gpt" in m.id]
        
        if not available_gpt:
            print("Không tìm thấy model GPT nào. Kiểm tra lại quyền hạn của API Key.")
        else:
            for model_id in available_gpt:
                print(f"Model ID: {model_id}")
                
    except Exception as e:
        print(f"Lỗi: {e}")
        print("Mẹo: Đảm bảo bạn đã có OPENAI_API_KEY=sk-... trong file .env")

if __name__ == "__main__":
    check_openai_models()