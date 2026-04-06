import api from './api';
import Cookies from 'js-cookie';

const API_URL = import.meta.env.VITE_BACKEND_API_URL;

export interface MessageInput {
  content: string;
  is_gen_mode?: boolean;
}

export interface StepItem {
  title: string;
  content: string;
  formula?: string;
}

export interface ChatResponse {
  image_url?: string;
  detected_text?: string;
  solution: string;
  steps: StepItem[];
}

export interface Message {
  id: number;
  session_id: number;
  sender_role: 'user' | 'assistant';
  content: string;
  reasoning_steps?: StepItem[]; // datatypes.JSON từ Go map về array
  created_at: string;
  updated_at: string;
}

export interface ChatSession {
  id: number;
  student_id: number;
  class_id?: number;
  title: string;
  session_status?: string;
  created_at: string;
  updated_at: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  pagination: {
    total: number;
    page: number;
    page_size: number;
  };
}

export interface HistoryResponse {
  data: Message[];
  has_more: boolean;
}



export const chatService = {
  getMySessions: async (page = 1, pageSize = 10): Promise<PaginatedResponse<ChatSession>> => {
    const response = await api.get<PaginatedResponse<ChatSession>>('/chat-sessions', {
      params: { page, page_size: pageSize }
    });
    return response.data; // Backend trả về { data: [], pagination: {} }
  },

  getSessionsByStudent: async (studentId: number, page = 1, pageSize = 10): Promise<PaginatedResponse<ChatSession>> => {
    // Đường dẫn này phải khớp với route định nghĩa trong Go (ví dụ: /chat-sessions/student/:student_id)
    const response = await api.get<PaginatedResponse<ChatSession>>(`/chat-sessions/students/${studentId}/sessions`, {
      params: { page, page_size: pageSize }
    });
    return response.data;
  },

  getChatHistory: async (sessionId: number, lastId?: number, pageSize = 20): Promise<HistoryResponse> => {
    const response = await api.get<HistoryResponse>(`/chat-sessions/${sessionId}/messages`, {
      params: {
        last_id: lastId,
        page_size: pageSize
      }
    });
    return response.data; // Backend trả về { data: [], has_more: bool }
  },

  createSession: async (classId?: number, title?: string): Promise<ChatSession> => {
    const response = await api.post<ChatSession>('/chat-sessions', {
      class_id: classId,
      title: title || "Cuộc hội thoại mới"
    });
    return response.data; // Backend trả về trực tiếp Object Session
  },

  sendMessageStream: async (
    sessionId: number,
    content: string,
    isGenMode: boolean = false,
    onChunk: (chunk: string) => void,
    onDone: () => void,
    onError: (err: any) => void
  ) => {
    try {
      const token = Cookies.get('token');
      const response = await fetch(`${API_URL}/chat-sessions/${sessionId}/messages`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
        },
        body: JSON.stringify({ content, is_gen_mode: isGenMode })
      });

      if (response.status === 202) {
        const result = await response.json();
        onChunk(result.message || "Hệ thống đang khởi tạo bài tập...");
        onDone();
        return;
      }

      if (!response.body) throw new Error("No response body from server");

      const reader = response.body.getReader();
      const decoder = new TextDecoder("utf-8");
      let leftover = "";

      while (true) {
        const { value, done } = await reader.read();

        if (done) {
          // Xử lý nốt phần còn sót lại cuối cùng trước khi đóng stream
          const finalChunk = decoder.decode();
          const finalCombined = leftover + finalChunk;
          if (finalCombined.trim().startsWith('data: ')) {
            try {
              const dataContent = finalCombined.replace('data: ', '').trim();
              if (dataContent !== '[DONE]') {
                const json = JSON.parse(dataContent);
                if (json.content) onChunk(json.content);
              }
            } catch (e) { }
          }
          break;
        }

        // Giải mã chunk byte hiện tại
        // {stream: true} cực kỳ quan trọng để xử lý các ký tự Unicode bị cắt đôi
        const chunk = decoder.decode(value, { stream: true });
        const lines = (leftover + chunk).split('\n');

        // Dòng cuối cùng có thể chưa hoàn chỉnh, giữ lại để nối với chunk sau
        leftover = lines.pop() || "";

        for (const line of lines) {
          const trimmedLine = line.trim();
          if (!trimmedLine || !trimmedLine.startsWith('data: ')) continue;

          const dataContent = trimmedLine.replace('data: ', '').trim();

          // Kiểm tra tín hiệu kết thúc
          if (dataContent === '[DONE]') {
            onDone();
            return;
          }

          try {
            // Parse JSON để lấy content (tự động giải mã Unicode \uXXXX)
            const json = JSON.parse(dataContent);
            if (json.content) {
              onChunk(json.content);
            } else if (json.error) {
              onError(json.error);
            }
          } catch (e) {
            console.warn("Could not parse stream line:", dataContent);
          }
        }
      }
    } catch (err) {
      onError(err);
    }
  },

  // 5. Gửi ảnh (POST /chat-sessions/upload-image)
  uploadMathImage: async (file: File): Promise<ChatResponse> => {
    const formData = new FormData();
    formData.append('image', file);
    const response = await api.post<ChatResponse>('/chat-sessions/upload-image', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    });
    return response.data;
  },

  // 6. Giải toán Mock (POST /chat-sessions/solve) - Tương ứng SolveMock trong Go
  solveMathText: async (message: string): Promise<ChatResponse> => {
    const response = await api.post<ChatResponse>('/chat-sessions/solve', {
      message: message
    });
    return response.data;
  }
};