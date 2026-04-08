import api from './api'; // Import instance axios bạn đã tạo

const REPORT_ENDPOINT = '/reports/hardest-topics';

const reportService = {

  getHardestTopicsGlobal: async () => {
    try {
      const response = await api.get(REPORT_ENDPOINT);
      return response.data;
    } catch (error) {
      console.error("Error fetching global hardest topics:", error);
      throw error;
    }
  },

  getHardestTopicsByClass: async (classId: number | string): Promise<any> => {
    try {
      const response = await api.get(REPORT_ENDPOINT, {
        params: { class_id: classId }
      });
      return response.data;
    } catch (error) {
      console.error(`Error fetching hardest topics for class ${classId}:`, error);
      throw error;
    }
  },

  getHardestTopicsByGrade: async (gradeLevel: number | string): Promise<any> => {
    try {
      const response = await api.get(REPORT_ENDPOINT, {
        params: { grade_level: gradeLevel }
      });
      return response.data;
    } catch (error) {
      console.error(`Error fetching hardest topics for grade ${gradeLevel}:`, error);
      throw error;
    }
  }
};

export default reportService;