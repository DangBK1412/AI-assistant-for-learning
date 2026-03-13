import React, { useState, useEffect, useRef } from 'react';
import { ChevronRight, Folder, FileText, Loader2, Plus } from 'lucide-react';
import { learningResourceService, type UploadDocumentRequest } from '../services/learning-rsc';
import { useAuth } from '../context/AuthContext';

/* =======================
    Types
======================= */
type Grade = 6 | 7 | 8 | 9 | number;

interface Lesson {
  id: number;
  title: string;
  subject_category: string;
  grade_level: number;
}

const Lessons: React.FC = () => {
  // Giả sử lấy role từ AuthContext/Redux. Ở đây tôi để mặc định là admin để test.
  const { user } = useAuth();
  // type Role = 'admin' | 'teacher' | 'student' | string;

  // const userRole : Role = 'student'; 
  // const canUpload = userRole === 'admin' || userRole === 'teacher';
  const canUpload = user?.role === 'admin' || user?.role === 'teacher';

  const [selectedGrade, setSelectedGrade] = useState<Grade>(6);
  const [lessons, setLessons] = useState<Lesson[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [uploading, setUploading] = useState<boolean>(false);
  
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [pagination, setPagination] = useState({ page: 1, totalPages: 1 });

  const grades: Grade[] = [6, 7, 8, 9];

  const fetchLessons = async (grade: number, page: number) => {
    setLoading(true);
    try {
      const response = await learningResourceService.getFiles({
        page: page,
        page_size: 10,
        grade_level: grade,
      });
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

  useEffect(() => {
    fetchLessons(selectedGrade, 1);
  }, [selectedGrade]);

  // Logic xử lý Upload
  const handleUploadClick = () => {
    fileInputRef.current?.click();
  };

  const handleFileChange = async (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;

    // 1. Kiểm tra định dạng đuôi file
    const allowedExtensions = /(\.doc|\.docx|\.pdf)$/i;
    if (!allowedExtensions.exec(file.name)) {
      alert('Chỉ chấp nhận định dạng .doc, .docx và .pdf');
      event.target.value = ''; 
      return;
    }

    setUploading(true);
    try {
      const uploadData: UploadDocumentRequest = {
          file: file,
          title: file.name, // Lấy tên file làm title hoặc từ một input khác
          grade_level: selectedGrade,
          // class_id: currentClassId // Thêm nếu cần
      };

      await learningResourceService.upload(uploadData);
      
      console.log("Đã upload file thành công:", file.name);
      alert('Tải lên thành công!');
      
      // Refresh lại danh sách
      fetchLessons(selectedGrade, 1);
    } catch (error) {
      alert('Có lỗi xảy ra khi tải file lên.');
    } finally {
      setUploading(false);
      if (fileInputRef.current) fileInputRef.current.value = '';
    }
  };

  return (
    <div className="p-8">
      {/* Header Section */}
      <div className="flex justify-between items-center mb-8">
        <h2 className="text-2xl font-bold text-gray-800">
          Thư viện bài giảng
        </h2>

        {canUpload && (
          <div className="flex items-center gap-3">
            <input 
              type="file"
              ref={fileInputRef}
              onChange={handleFileChange}
              // Giới hạn loại file ngay từ hộp thoại chọn file của hệ điều hành
              accept=".doc,.docx,.pdf,application/msword,application/vnd.openxmlformats-officedocument.wordprocessingml.document,application/pdf"
              className="hidden"
            />
            <button 
              onClick={handleUploadClick}
              disabled={uploading}
              className="flex items-center gap-2 bg-indigo-600 hover:bg-indigo-700 text-white px-5 py-2.5 rounded-xl font-semibold transition-all shadow-md active:scale-95 disabled:bg-indigo-300 disabled:cursor-not-allowed"
            >
              {uploading ? (
                <Loader2 className="animate-spin" size={20} />
              ) : (
                <Plus size={20} />
              )}
              {uploading ? 'Đang xử lý...' : 'Tải lên tài liệu'}
            </button>
          </div>
        )}
      </div>

      <div className="flex gap-6 h-[calc(100vh-220px)]">
        {/* Sidebar */}
        <div className="w-1/4 bg-white rounded-2xl shadow-sm border border-gray-100 p-5">
          <h3 className="font-bold text-gray-500 uppercase text-xs tracking-wider mb-4 px-2">Phân loại khối lớp</h3>
          <div className="space-y-1">
            {grades.map((grade) => (
              <button
                key={grade}
                onClick={() => setSelectedGrade(grade)}
                className={`w-full text-left px-4 py-3.5 rounded-xl flex items-center justify-between transition-all ${
                  selectedGrade === grade
                    ? 'bg-indigo-50 text-indigo-700 shadow-sm shadow-indigo-100'
                    : 'text-gray-600 hover:bg-gray-50'
                }`}
              >
                <span className="flex items-center gap-3 font-medium">
                  <Folder size={20} className={selectedGrade === grade ? 'text-indigo-500' : 'text-gray-400'} />
                  Khối lớp {grade}
                </span>
                {selectedGrade === grade && <ChevronRight size={18} />}
              </button>
            ))}
          </div>
        </div>

        {/* Lesson list */}
        <div className="flex-1 bg-white rounded-2xl shadow-sm border border-gray-100 p-6 flex flex-col overflow-hidden">
          <div className="flex justify-between items-center mb-6 border-b border-gray-50 pb-4">
            <h3 className="text-xl font-bold text-gray-800">
              Chương trình học Khối {selectedGrade}
            </h3>
            {loading && <Loader2 className="animate-spin text-indigo-500" size={20} />}
          </div>

          <div className="flex-1 overflow-y-auto pr-2 custom-scrollbar">
            {!loading && lessons.length === 0 ? (
              <div className="flex flex-col items-center justify-center h-full text-gray-400">
                <FileText size={48} className="mb-4 opacity-20" />
                <p>Chưa có dữ liệu bài học cho khối này.</p>
              </div>
            ) : (
              <div className="grid grid-cols-1 xl:grid-cols-2 gap-4">
                {lessons.map((lesson) => (
                  <div
                    key={lesson.id}
                    className="p-4 border border-gray-100 rounded-xl hover:border-indigo-200 hover:shadow-lg hover:shadow-indigo-50 transition-all cursor-pointer group bg-gray-50/50"
                  >
                    <div className="flex gap-4">
                      <div className="bg-white p-3 rounded-xl border border-gray-100 text-indigo-500 shadow-sm">
                        <FileText size={24} />
                      </div>
                      <div className="flex-1">
                        <h4 className="font-bold text-gray-800 group-hover:text-indigo-600 transition line-clamp-1">
                          {lesson.title}
                        </h4>
                        <p className="text-xs font-medium text-gray-400 mt-1 uppercase tracking-wide">
                          {lesson.subject_category || 'Tài liệu tham khảo'}
                        </p>
                      </div>
                    </div>
                    <div className="mt-4 pt-3 border-t border-gray-100 flex justify-end">
                      <button className="text-xs font-bold text-indigo-600 hover:bg-indigo-600 hover:text-white border border-indigo-100 bg-white px-4 py-1.5 rounded-lg transition-colors">
                        Xem chi tiết
                      </button>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>

          {/* Pagination */}
          {pagination.totalPages > 1 && (
            <div className="mt-6 pt-4 border-t border-gray-100 flex justify-center gap-3">
              <button 
                disabled={pagination.page === 1}
                onClick={() => fetchLessons(selectedGrade, pagination.page - 1)}
                className="px-4 py-2 text-sm font-medium border rounded-lg hover:bg-gray-50 disabled:opacity-40"
              >
                Trước
              </button>
              <div className="flex items-center px-4 text-sm font-semibold text-gray-600">
                {pagination.page} / {pagination.totalPages}
              </div>
              <button 
                disabled={pagination.page === pagination.totalPages}
                onClick={() => fetchLessons(selectedGrade, pagination.page + 1)}
                className="px-4 py-2 text-sm font-medium border rounded-lg hover:bg-gray-50 disabled:opacity-40"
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