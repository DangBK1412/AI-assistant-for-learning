import React, { useState, useEffect, useCallback } from 'react';
import { Users, BookOpen, ChevronRight, ChevronLeft, Loader2 } from 'lucide-react';
import { academicService } from '../../services/academic';

/* =======================
   Types
======================= */
interface Props {
  // Cập nhật để truyền cả ID và Name
  onSelectClass: (classId: number, className: string) => void;
}

const ClassList: React.FC<Props> = ({ onSelectClass }) => {
  const [classes, setClasses] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [currentPage, setCurrentPage] = useState(1);
  const [isLoading, setIsLoading] = useState(false);
  const classesPerPage = 6;

  // 1. Mock Data dự phòng
  const mockClasses = [
    { id: 1, class_name: '12A1', grade_level: 12, status: 'active' },
    { id: 2, class_name: '12A5', grade_level: 12, status: 'active' },
    { id: 3, class_name: '11B2', grade_level: 11, status: 'active' },
    { id: 4, class_name: '10C1', grade_level: 10, status: 'active' },
    { id: 5, class_name: '12D3', grade_level: 12, status: 'active' },
    { id: 6, class_name: '11A2', grade_level: 11, status: 'active' },
  ];

  // 2. Logic Fetch Data
  const fetchClasses = useCallback(async () => {
    setIsLoading(true);
    try {
      const response = await academicService.getMyClasses(currentPage, classesPerPage);
      
      // Nếu có dữ liệu từ API
      if (response && response.data) {
        setClasses(response.data);
        setTotal(response.total);
      } else {
        // Fallback dùng mock data nếu API trống
        setClasses(mockClasses);
        setTotal(mockClasses.length);
      }
    } catch (error) {
      console.error("Lỗi khi tải danh sách lớp học, sử dụng mock data:", error);
      setClasses(mockClasses);
      setTotal(mockClasses.length);
    } finally {
      setIsLoading(false);
    }
  }, [currentPage]);

  useEffect(() => {
    fetchClasses();
  }, [fetchClasses]);

  // 3. Logic Phân trang
  const totalPages = Math.ceil(total / classesPerPage);
  const startIdx = (currentPage - 1) * classesPerPage + 1;
  const endIdx = Math.min(currentPage * classesPerPage, total);

  return (
    <div className="space-y-8 relative">
      {/* Loading Overlay */}
      {isLoading && (
        <div className="absolute inset-0 bg-white/40 backdrop-blur-[1px] z-10 flex items-center justify-center min-h-[400px]">
          <Loader2 className="animate-spin text-indigo-600" size={40} />
        </div>
      )}

      {/* Grid Danh sách lớp */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {classes.map((cls) => (
          <div 
            key={cls.id}
            onClick={() => onSelectClass(Number(cls.id), cls.class_name)}
            className="bg-white p-6 rounded-xl border border-gray-100 shadow-sm hover:shadow-md hover:border-indigo-300 transition-all cursor-pointer group flex flex-col justify-between"
          >
            <div>
              <div className="flex justify-between items-start mb-4">
                <div className="p-3 bg-indigo-50 rounded-lg text-indigo-600 group-hover:bg-indigo-600 group-hover:text-white transition-colors">
                  <BookOpen size={24} />
                </div>
                <span className="text-[10px] font-bold uppercase tracking-wider bg-green-100 text-green-700 px-2 py-1 rounded">
                  {cls.status === 'archived' ? 'Đã kết thúc' : 'Đang hoạt động'}
                </span>
              </div>
              <h3 className="text-xl font-bold text-gray-800 mb-1">Lớp {cls.class_name}</h3>
              <p className="text-gray-500 text-sm mb-4 font-medium">Khối: {cls.grade_level}</p>
            </div>

            <div className="flex items-center justify-between pt-4 border-t border-gray-50 text-sm text-gray-600">
              <div className="flex items-center gap-1 font-medium text-gray-700">
                <Users size={16} className="text-gray-400" />
                <span>Chi tiết học sinh</span>
              </div>
              <div className="flex items-center text-indigo-600 font-bold group-hover:translate-x-1 transition-transform">
                Vào lớp <ChevronRight size={16} />
              </div>
            </div>
          </div>
        ))}
      </div>

      {/* 4. Pagination UI */}
      {total > 0 && (
        <div className="flex items-center justify-between bg-white px-6 py-4 rounded-xl border border-gray-100 shadow-sm">
          <p className="text-sm text-gray-500">
            Hiển thị <span className="font-semibold text-gray-800">{startIdx}-{endIdx}</span> trên <span className="font-semibold text-gray-800">{total}</span> lớp học
          </p>
          
          <div className="flex items-center gap-2">
            <button
              onClick={() => setCurrentPage(prev => Math.max(prev - 1, 1))}
              disabled={currentPage === 1 || isLoading}
              className="p-2 border border-gray-200 rounded-lg hover:bg-gray-50 disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
            >
              <ChevronLeft size={20} />
            </button>

            {/* Hiển thị số trang */}
            {[...Array(totalPages)].map((_, index) => (
              <button
                key={index + 1}
                onClick={() => setCurrentPage(index + 1)}
                disabled={isLoading}
                className={`w-10 h-10 text-sm font-bold rounded-lg transition-colors ${
                  currentPage === index + 1
                    ? 'bg-indigo-600 text-white shadow-md shadow-indigo-200'
                    : 'text-gray-600 hover:bg-gray-100'
                }`}
              >
                {index + 1}
              </button>
            ))}

            <button
              onClick={() => setCurrentPage(prev => Math.min(prev + 1, totalPages))}
              disabled={currentPage === totalPages || isLoading}
              className="p-2 border border-gray-200 rounded-lg hover:bg-gray-50 disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
            >
              <ChevronRight size={20} />
            </button>
          </div>
        </div>
      )}
    </div>
  );
};

export default ClassList;