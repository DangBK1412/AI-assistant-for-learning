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

const normalizeStreamChunk = (previousText: string, chunk: string): string => {
  // If chunk is long and has no spaces, try to insert spaces before numbers or punctuation
  if (chunk.length > 10 && !/\s/.test(chunk)) {
    chunk = chunk.replace(/(\d+)/g, ' $1');
    chunk = chunk.replace(/([.!?])/g, '$1 ');
    chunk = chunk.replace(/([A-Z\u00C0-\u00DF])/g, ' $1'); // Insert space before uppercase or accented uppercase
  }
  if (!previousText) return chunk.trim();
  const lastChar = previousText.slice(-1);
  const firstChar = chunk[0];
  if (/\s/.test(lastChar) || /\s/.test(firstChar)) return chunk;
  if (/[a-zA-Z\u00C0-\u017F]/.test(lastChar) && /[a-zA-Z\u00C0-\u017F]/.test(firstChar)) {
    return ` ${chunk}`;
  }
  return chunk;
};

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
  sendMessageStream: async (
    sessionId: number,
    content: string,
    genMode: boolean,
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
        'Authorization': `Bearer ${token}`
      },
      body: JSON.stringify({ content, is_gen_mode: genMode }),
    });

    if (!response.ok) {
      onError(`HTTP ${response.status}`);
      return;
    }

    const reader = response.body?.getReader();
    if (!reader) return;

    const decoder = new TextDecoder();
    let buffer = '';
    let previousText = '';

    const processEvents = (events: string[]) => {
      for (const event of events) {
        const dataLine = event
          .split('\n')
          .find(line => line.startsWith('data:'));

        if (!dataLine) continue;

        const raw = dataLine.slice(5).trim();
        if (raw === '[DONE]') {
          onDone();
          return true;
        }

        try {
          const parsed = JSON.parse(raw);
          const hasContent = typeof parsed.content === 'string' && parsed.content.length > 0;

          if ((parsed.status === 'streaming' || parsed.status === 'completed') && hasContent) {
            const chunk = normalizeStreamChunk(previousText, parsed.content);
            previousText += chunk;
            onChunk(chunk);
          }

          if (parsed.status === 'completed') {
            onDone();
            return true;
          }

          if (parsed.status === 'error') {
            onError(parsed.content || 'Lỗi từ server AI');
            return true;
          }
        } catch {
          // ignore malformed JSON
        }
      }
      return false;
    };

    while (true) {
      const { value, done } = await reader.read();
      if (value) {
        buffer += decoder.decode(value, { stream: true });
      }

      const events = buffer.split('\n\n');
      buffer = events.pop() ?? '';

      if (processEvents(events)) {
        return;
      }

      if (done) {
        if (buffer.trim()) {
          processEvents([buffer]);
        }
        onDone();
        break;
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