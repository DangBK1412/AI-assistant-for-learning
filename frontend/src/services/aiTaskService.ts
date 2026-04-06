import api from './api';

export interface AITaskStatus {
  task_id: string;
  status: 'PENDING' | 'STARTED' | 'SUCCESS' | 'FAILURE' | 'RETRY';
  result?: any;
  progress?: number;
  error?: string;
}

export interface GenQuestionRequest {
  topic_id: number;
  difficulty: 'easy' | 'medium' | 'hard';
}

export const aiTaskService = {
  /**
   * Yêu cầu tạo bài tập mới (Manual) 
   * Thường dùng khi User nhấn nút "Tạo bài tập mới" trong tab Luyện tập
   */
  generateQuestions: async (data: GenQuestionRequest): Promise<{ task_id: string }> => {
    const response = await api.post('/ai-tasks/generate-questions', data);
    return response.data;
  },

  /**
   * Kiểm tra trạng thái của một task Celery bất kỳ
   * Dùng để polling từ Frontend khi hiển thị loading bài tập
   */
  getTaskStatus: async (taskId: string): Promise<AITaskStatus> => {
    const response = await api.get<AITaskStatus>(`/ai-tasks/status/${taskId}`);
    return response.data;
  },

  /**
   * Lấy gợi ý học tập dựa trên phân tích lỗi (Mistake Analysis)
   * Gọi sau khi Celery đã xử lý xong các mốc milestone
   */
  getLearningAdvice: async (sessionId: number): Promise<{ advice: string }> => {
    const response = await api.get(`/ai-tasks/sessions/${sessionId}/advice`);
    return response.data;
  }
};