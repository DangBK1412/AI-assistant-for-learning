import api from './api';

const FEEDBACK_PATH = '/feedbacks';

export interface AIFeedback {
  id: number;
  user_id?: number;
  message_id: number;
  feedback_category: 'error' | 'inaccurate' | 'other' | 'correct_but_complex';
  rating: number;
  comment: string;
  review_status: 'pending' | 'reviewed' | 'ignored' | 'applied';
  reviewer_note?: string;
  reviewed_by?: number;
  created_at: string;
  updated_at: string;
}

export interface CreateFeedbackDTO {
  message_id: number;
  feedback_category: string;
  rating: number;
  comment: string;
}

export interface ReviewFeedbackDTO {
  review_status: 'reviewed' | 'ignored' | 'applied';
  reviewer_note: string;
}

export interface PaginationResponse<T> {
  data: T[];
  pagination: {
    total: number;
    page: number;
    pageSize: number;
  };
}

export const feedbackService = {
  submitFeedback: async (data: CreateFeedbackDTO): Promise<AIFeedback> => {
    const response = await api.post(FEEDBACK_PATH, data);
    return response.data;
  },

  getAllFeedbacks: async (
    page: number = 1, 
    pageSize: number = 10, 
    status?: string
  ): Promise<PaginationResponse<AIFeedback>> => {
    const response = await api.get(FEEDBACK_PATH, {
      params: { page, pageSize, status },
    });
    return response.data;
  },

  getFeedbackById: async (id: number): Promise<AIFeedback> => {
    const response = await api.get(`${FEEDBACK_PATH}/${id}`);
    return response.data;
  },

  reviewFeedback: async (id: number, data: ReviewFeedbackDTO): Promise<{ message: string }> => {
    const response = await api.patch(`${FEEDBACK_PATH}/${id}/review`, data);
    return response.data;
  },

  getMessageFeedbacks: async (messageId: number): Promise<AIFeedback[]> => {
    const response = await api.get(`/messages/${messageId}/feedbacks`);
    return response.data;
  }
};