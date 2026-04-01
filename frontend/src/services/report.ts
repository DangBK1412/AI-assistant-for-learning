import api from './api'; // Import instance axios bạn đã tạo

const REPORT_ENDPOINT = '/reports/hardest-topics';

const reportService = {
  /**
   * HÀM 1: Lấy Top 10 chủ đề khó nhất trên toàn hệ thống (Không filter)
   * @returns {Promise} Danh sách 10 chủ đề
   */
  getHardestTopicsGlobal: async () => {
    try {
      const response = await api.get(REPORT_ENDPOINT);
      return response.data;
    } catch (error) {
      console.error("Error fetching global hardest topics:", error);
      throw error;
    }
  },

  /**
   * HÀM 2: Lấy Top 10 theo một lớp cụ thể (Filter class_id)
   * @param {number|string} classId - ID của lớp học
   * @returns {Promise}
   */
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

  /**
   * HÀM 3: Lấy Top 10 theo khối lớp (Filter grade_level 6-9)
   * @param {number|string} gradeLevel - Khối lớp (6, 7, 8 hoặc 9)
   * @returns {Promise}
   */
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