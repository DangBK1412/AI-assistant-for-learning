import api from './api';

export interface StepItem {
  title: string;
  content: string;
  formula?: string;
}

export interface ChatResponse {
  image_url?: string;
  detected_text: string;
  solution: string;
  steps: StepItem[];
}

export const chatService = {
  // Gửi ảnh bài tập
  uploadMathImage: async (file: File): Promise<ChatResponse> => {
    const formData = new FormData();
    formData.append('image', file);
    const response = await api.post<ChatResponse>('/chat-sessions/upload-image', formData);
    return response.data;
  },

  // Gửi câu hỏi bằng chữ
  solveMathText: async (message: string): Promise<ChatResponse> => {
    const response = await api.post<ChatResponse>('/chat-sessions/solve', { message });
    return response.data;
  }
};