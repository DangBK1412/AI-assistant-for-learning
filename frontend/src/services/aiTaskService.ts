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
  generateQuestions: async (data: GenQuestionRequest): Promise<{ task_id: string }> => {
    const response = await api.post('/ai-tasks/generate-questions', data);
    return response.data;
  },

  getTaskStatus: async (taskId: string): Promise<AITaskStatus> => {
    const response = await api.get<AITaskStatus>(`/ai-tasks/status/${taskId}`);
    return response.data;
  },

  getLearningAdvice: async (sessionId: number): Promise<{ advice: string }> => {
    const response = await api.get(`/ai-tasks/sessions/${sessionId}/advice`);
    return response.data;
  }
};