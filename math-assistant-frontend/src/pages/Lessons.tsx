import React, { useState, useEffect } from 'react';
import { ChevronRight, Folder, FileText, Loader2 } from 'lucide-react';
import { learningResourceService } from '../services/learning-rsc';

/* =======================
    Types
======================= */
type Grade = 10 | 11 | 12 | number;

interface Lesson {
  id: number;
  title: string;
  subject_category: string; // Khớp với trường 'subject' từ Go
  grade_level: number;
}

/* =======================
    Component
======================= */
const Lessons: React.FC = () => {
  // 1. Quản lý State cho dữ liệu thực tế
  const [selectedGrade, setSelectedGrade] = useState<Grade>(10);
  const [lessons, setLessons] = useState<Lesson[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  
  // State cho phân trang (nếu Backend có hỗ trợ)
  const [pagination, setPagination] = useState({
    page: 1,
    totalPages: 1
  });

  const grades: Grade[] = [10, 11, 12];

  // 2. Hàm gọi API
  const fetchLessons = async (grade: number, page: number) => {
    setLoading(true);
    try {
      const response = await learningResourceService.getFiles({
        page: page,
        page_size: 10,
        grade_level: grade,
        // subject: "Toán" // Có thể thêm filter môn học nếu cần
      });

      // Map dữ liệu từ API PagingResponse
      setLessons(response.items);
      setPagination({
        page: response.current_page,
        totalPages: response.total_pages
      });
    } catch (error) {
      console.error("Lỗi khi lấy danh sách bài học:", error);
    } finally {
      setLoading(false);
    }
  };

  // 3. Effect chạy khi đổi khối lớp hoặc đổi trang
  useEffect(() => {
    fetchLessons(selectedGrade, 1);
  }, [selectedGrade]);

  return (
    <div className="p-8">
      <h2 className="text-2xl font-bold text-gray-800 mb-6">
        Thư viện bài giảng
      </h2>

      <div className="flex gap-6 h-[calc(100vh-200px)]">
        {/* Sidebar */}
        <div className="w-1/4 bg-white rounded-xl shadow-sm border border-gray-100 p-4">
          <h3 className="font-semibold text-gray-700 mb-4 px-2">Khối Lớp</h3>
          <div className="space-y-2">
            {grades.map((grade) => (
              <button
                key={grade}
                onClick={() => setSelectedGrade(grade)}
                className={`w-full text-left px-4 py-3 rounded-lg flex items-center justify-between transition ${
                  selectedGrade === grade
                    ? 'bg-indigo-50 text-indigo-700 font-medium'
                    : 'text-gray-600 hover:bg-gray-50'
                }`}
              >
                <span className="flex items-center gap-2">
                  <Folder size={18} className={selectedGrade === grade ? 'text-indigo-500' : 'text-gray-400'} />
                  Khối {grade}
                </span>
                {selectedGrade === grade && <ChevronRight size={16} />}
              </button>
            ))}
          </div>
        </div>

        {/* Lesson list */}
        <div className="flex-1 bg-white rounded-xl shadow-sm border border-gray-100 p-6 overflow-y-auto">
          <div className="flex justify-between items-center mb-4 border-b border-gray-100 pb-2">
            <h3 className="text-xl font-bold text-gray-800">
              Chương trình Toán Khối {selectedGrade}
            </h3>
            {loading && <Loader2 className="animate-spin text-indigo-500" size={20} />}
          </div>

          {/* Hiển thị danh sách hoặc trạng thái trống */}
          {!loading && lessons.length === 0 ? (
            <div className="text-center py-20 text-gray-400">
              Chưa có dữ liệu bài học cho khối này.
            </div>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {lessons.map((lesson) => (
                <div
                  key={lesson.id}
                  className="p-4 border border-gray-200 rounded-lg hover:border-indigo-300 hover:shadow-md transition cursor-pointer group bg-gray-50"
                >
                  <div className="flex gap-3">
                    <div className="bg-white p-2 rounded-lg border border-gray-100 text-indigo-500">
                      <FileText size={24} />
                    </div>
                    <div>
                      <h4 className="font-semibold text-gray-800 group-hover:text-indigo-600 transition line-clamp-1">
                        {lesson.title}
                      </h4>
                      <p className="text-sm text-gray-500 mt-1">
                        {lesson.subject_category || 'Tài liệu'}
                      </p>
                    </div>
                  </div>
                  <div className="mt-4 pt-3 border-t border-gray-200 flex justify-end">
                    <button className="text-xs font-semibold text-indigo-600 hover:text-indigo-800 bg-indigo-50 px-3 py-1 rounded-full">
                      Bắt đầu học
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}

          {/* Điều khiển phân trang (Nếu có nhiều trang) */}
          {pagination.totalPages > 1 && (
            <div className="mt-8 flex justify-center gap-2">
              <button 
                disabled={pagination.page === 1}
                onClick={() => fetchLessons(selectedGrade, pagination.page - 1)}
                className="px-4 py-2 border rounded-md disabled:opacity-50"
              >
                Trước
              </button>
              <span className="px-4 py-2">Trang {pagination.page} / {pagination.totalPages}</span>
              <button 
                disabled={pagination.page === pagination.totalPages}
                onClick={() => fetchLessons(selectedGrade, pagination.page + 1)}
                className="px-4 py-2 border rounded-md disabled:opacity-50"
              >
                Sau
              </button>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default Lessons;