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
  reasoning_steps?: StepItem[]; // datatypes.JSON từ Go map back to array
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
    return response.data; // Backend return { data: [], pagination: {} }
  },

  getSessionsByStudent: async (studentId: number, page = 1, pageSize = 10): Promise<PaginatedResponse<ChatSession>> => {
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
    return response.data; // Backend return { data: [], has_more: bool }
  },

  createSession: async (classId?: number, title?: string): Promise<ChatSession> => {
    const response = await api.post<ChatSession>('/chat-sessions', {
      class_id: classId,
      title: title || "Cuộc hội thoại mới"
    });
    return response.data; // backend return Object Session
  },

  // services/chat.ts
async sendMessageStream(
  sessionId: number,
  content: string,
  genMode: boolean,
  onChunk: (chunk: string) => void,
  onDone: () => void,
  onError: (err: any) => void
) {
  try {
    const token = Cookies.get('token');
    const response = await fetch(`${API_URL}/chat-sessions/${sessionId}/messages`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
      body: JSON.stringify({ content, is_gen_mode: genMode }),
    });

    const reader = response.body?.getReader();
    const decoder = new TextDecoder();
    let buffer = ""; // BIẾN QUAN TRỌNG: Lưu trữ phần dư của chunk trước

    if (!reader) return;

    while (true) {
      const { value, done } = await reader.read();
      if (done) {
        onDone();
        break;
      }

      // Cộng dồn dữ liệu mới vào buffer
      buffer += decoder.decode(value, { stream: true });

      // Chia buffer thành các dòng dựa trên ký tự xuống dòng của SSE (\n\n)
      const lines = buffer.split('\n');

      // Giữ lại phần tử cuối cùng vì có thể nó chưa kết thúc dòng (dòng bị cắt đôi)
      buffer = lines.pop() || "";

      for (const line of lines) {
        const trimmedLine = line.trim();
        if (!trimmedLine || !trimmedLine.startsWith('data: ')) continue;

        const dataStr = trimmedLine.replace('data: ', '').trim();

        if (dataStr === '[DONE]') {
          onDone();
          return;
        }

        // Sửa đoạn xử lý bên trong vòng lặp for (const line of lines)
      try {
        const parsed = JSON.parse(dataStr);
        
        // 1. Chỉ nhận content khi status là streaming
        if (parsed.status === 'streaming' && typeof parsed.content === 'string') {
          onChunk(parsed.content);
        }

        // 2. Xử lý khi hoàn tất (Lấy message_id hoặc ghi đè nội dung sạch nếu cần)
        if (parsed.status === 'completed') {
          console.log("Generation completed with ID:", parsed.message_id);
          // Bạn có thể truyền message_id vào onDone nếu cần
          onDone(); 
          return;
        }

        // 3. Xử lý lỗi từ Backend
        if (parsed.status === 'error') {
          onError(parsed.content || "Lỗi từ server AI");
          return;
        }
      } catch (e) {
        console.error("Lỗi parse dữ liệu SSE:", dataStr);
      }
      }
    }
  } catch (error) {
    onError(error);
  }
},

  uploadMathImage: async (file: File): Promise<ChatResponse> => {
    const formData = new FormData();
    formData.append('image', file);
    const response = await api.post<ChatResponse>('/chat-sessions/upload-image', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    });
    return response.data;
  },

  solveMathText: async (message: string): Promise<ChatResponse> => {
    const response = await api.post<ChatResponse>('/chat-sessions/solve', {
      message: message
    });
    return response.data;
  }
};