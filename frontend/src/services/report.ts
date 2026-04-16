import api from './api';

const REPORT_ENDPOINT = '/reports';

const reportService = {
  getStudentProgressChart: async (studentId: number | string) => {
    try {
      const response = await api.get(`${REPORT_ENDPOINT}/students/${studentId}/chart`);
      return response.data; // Trả về cấu trúc: { "7days": [...], "1month": [...], "5months": [...] }
    } catch (error) {
      console.error(`Error fetching chart data for student ${studentId}:`, error);
      throw error;
    }
  },

  getStudentProgressList: async (studentId: number | string) => {
    try {
      const response = await api.get(`${REPORT_ENDPOINT}/students/${studentId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching progress list for student ${studentId}:`, error);
      throw error;
    }
  },

  getHardestTopics: async (filters?: { class_id?: number | string; grade_level?: number | string }) => {
    try {
      const response = await api.get(`${REPORT_ENDPOINT}/hardest-topics`, {
        params: filters
      });
      return response.data;
    } catch (error) {
      console.error("Error fetching hardest topics:", error);
      throw error;
    }
  },

  getHardestTopicsGlobal: () => reportService.getHardestTopics(),
  
  getHardestTopicsByClass: (classId: number | string) => 
    reportService.getHardestTopics({ class_id: classId }),

  getHardestTopicsByGrade: (gradeLevel: number | string) => 
    reportService.getHardestTopics({ grade_level: gradeLevel })
};

export default reportService;