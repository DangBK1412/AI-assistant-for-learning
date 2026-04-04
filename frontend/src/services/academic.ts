import api from './api';

export interface Semester {
  id: number;
  academic_year: string;
  term: number;           // 1 hoặc 2
  semester_name: string;  // Chuỗi đã format sẵn: "2025-2026 - Kỳ 1"
  start_date: string;
  end_date: string;
  is_active: boolean;
  created_at?: string;
}

export interface StudentAcademicInfo {
  student_id: number;
  class_id: number;
  grade_level: number;
}

export interface CreateSemesterRequest {
  academic_year: string;
  term: number;
  start_date: string;
  end_date: string;
  is_active?: boolean;
}

export interface StudentGradeResponse {
  student_id: number;
  grade_level: number;
}

export interface Student {
  id: number | string;
  full_name: string;
  email: string;
  role: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  pageSize: number;
}

export interface CreateClassroomDTO {
  className: string;
  gradeLevel: number;
}

export interface Classroom {
  id: number;
  class_name: string;
  grade_level: number;
  teacher_id?: number;
  semester_id: number;
}

export const academicService = {
  getCurrentSemester: async (): Promise<Semester> => {
    // Lưu ý: Endpoint này trả về object Semester trực tiếp từ DTO SemesterResponse
    const response = await api.get<Semester>("/academic/semesters/active-semester");
    return response.data;
  },

  createSemester: async (data: CreateSemesterRequest): Promise<{ message: string; data: Semester }> => {
    const response = await api.post<{ message: string; data: Semester }>("/academic/semesters", data);
    return response.data;
  },

  getStudentsByClass: async (classId: number, page = 1, pageSize = 10): Promise<PaginatedResponse<Student>> => {
    const response = await api.get<PaginatedResponse<Student>>(
      `/academic/classrooms/${classId}/students`,
      { params: { page, pageSize } }
    );
    return response.data;
  },

  getStudentAcademicInfo: async (studentId: number | string): Promise<StudentAcademicInfo> => {
    const response = await api.get<StudentAcademicInfo>(`/academic/students/${studentId}/info`);
    return response.data;
  },

  getStudentGrade: async (studentId: number): Promise<StudentGradeResponse> => {
    const response = await api.get<StudentGradeResponse>(`/academic/students/${studentId}`);
    return response.data;
  },

  getMyClasses: async (page = 1, pageSize = 10, semesterId?: number): Promise<PaginatedResponse<any>> => {
    const response = await api.get<PaginatedResponse<any>>(`/academic/classrooms`, {
      params: { page, pageSize, semester_id: semesterId }
    });
    return response.data;
  },

  getClassroom: async (classId: number): Promise<Classroom> => {
    const response = await api.get<Classroom>(`/academic/classrooms/${classId}`);
    return response.data;
  },

  createClassroom: async (data: CreateClassroomDTO): Promise<{ message: string; data: Classroom }> => {
    const response = await api.post<{ message: string; data: Classroom }>(
      '/academic/classrooms',
      data
    );
    return response.data;
  }
};