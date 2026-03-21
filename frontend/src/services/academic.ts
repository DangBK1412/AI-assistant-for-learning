import api from './api'; // Giả sử file cấu hình axios của bạn tên là api.ts

/* =======================
    Interfaces
======================= */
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

/* =======================
    Service Functions
======================= */
export const academicService = {
  /**
   * Lấy khối lớp (Grade Level) của học sinh dựa trên ID
   * Endpoint: GET /academic/students/:id
   */
  getStudentGrade: async (studentId: number): Promise<StudentGradeResponse> => {
    const response = await api.get<StudentGradeResponse>(`/academic/students/${studentId}`);
    return response.data;
  },

  /**
   * Lấy thông tin chi tiết lớp học
   * Endpoint: GET /academic/classrooms/:id
   */
  getClassroom: async (classId: number): Promise<Classroom> => {
    const response = await api.get<Classroom>(`/academic/classrooms/${classId}`);
    return response.data;
  },

  /**
   * Tạo lớp học mới (Dành cho Admin/Teacher)
   * Endpoint: POST /academic/classrooms
   */
  createClassroom: async (data: Partial<Classroom>): Promise<{ success: string }> => {
    const response = await api.post<{ success: string }>('/academic/classrooms', data);
    return response.data;
  }
};