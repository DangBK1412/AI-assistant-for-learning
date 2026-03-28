import api from './api';

export interface Semester {
  id: number;
  name: string;
  start_date: string;
  end_date: string;
  is_active: boolean;
}

export interface CreateSemesterRequest {
  name: string;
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
  // Các field khác từ model User của bạn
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
    const response = await api.get<Semester>("/academic/semesters/active-semester");
    return response.data;
  },

  createSemester: async (data: CreateSemesterRequest): Promise<{ success: string }> => {
    const response = await api.post("/academic/semesters", data);
    return response.data;
  },

  getStudentsByClass: async (classId: number, page = 1, pageSize = 10): Promise<PaginatedResponse<Student>> => {
    const response = await api.get<PaginatedResponse<Student>>(
      `/academic/classrooms/${classId}/students`,
      { params: { page, pageSize } }
    );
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