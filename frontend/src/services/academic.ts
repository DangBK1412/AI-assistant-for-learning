import api from './api';

export interface StudentGradeResponse {
  student_id: number;
  grade_level: number;
}

export interface Classroom {
  id: number;
  class_name: string;
  grade: number;
  teacher_id?: number;
  semester_id: number;
}

export const academicService = {
  getStudentGrade: async (studentId: number): Promise<StudentGradeResponse> => {
    const response = await api.get<StudentGradeResponse>(`/academic/students/${studentId}`);
    return response.data;
  },

  // need update
  getClassroom: async (classId: number): Promise<Classroom> => {
    const response = await api.get<Classroom>(`/academic/classrooms/${classId}`);
    return response.data;
  },

  // need update
  createClassroom: async (data: Partial<Classroom>): Promise<{ success: string }> => {
    const response = await api.post<{ success: string }>('/academic/classrooms', data);
    return response.data;
  }
};