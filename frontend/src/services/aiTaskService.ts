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

export interface AIConfig {
  id?: number;
  student_id: number;
  class_id: number | null;
  detail_level: number;      // Bậc 1-5
  prompt_frequency: number;  // Bậc 1-5
  difficulty_level: number;  // Bậc 1-5
  teaching_style?: string;
}

export interface UpdateClassConfigPayload {
  class_id: number;
  detail_level: number;
  prompt_frequency: number;
  difficulty_level: number;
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
  },

  getAIConfig: async (classId?: number): Promise<AIConfig> => {
    const response = await api.get('/ai/config', {
      params: { class_id: classId }
    });
    return response.data;
  },

  updateClassConfig: async (data: UpdateClassConfigPayload): Promise<{ message: string }> => {
    const response = await api.post('/ai/class-config', data);
    return response.data;
  }
};