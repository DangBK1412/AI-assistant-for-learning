import React, { useState } from 'react';
import { Users, BookOpen, ChevronRight, ChevronLeft } from 'lucide-react';

/* =======================
   Types
======================= */
interface ClassItem {
  id: string;
  name: string;
  studentCount: number;
  subject: string;
  status: 'active' | 'archived';
}

interface Props {
  onSelectClass: (className: string) => void;
}

const ClassList: React.FC<Props> = ({ onSelectClass }) => {
  const [currentPage, setCurrentPage] = useState(1);
  const classesPerPage = 6;

  // 1. Mock Data: Tạo 12 lớp để đủ sang trang thứ 2
  const allClasses: ClassItem[] = [
    { id: 'C01', name: '12A1', studentCount: 45, subject: 'Toán học', status: 'active' },
    { id: 'C02', name: '12A5', studentCount: 42, subject: 'Toán học', status: 'active' },
    { id: 'C03', name: '11B2', studentCount: 38, subject: 'Toán học', status: 'active' },
    { id: 'C04', name: '10C1', studentCount: 40, subject: 'Vật lý', status: 'active' },
    { id: 'C05', name: '12D3', studentCount: 35, subject: 'Toán học', status: 'active' },
    { id: 'C06', name: '11A2', studentCount: 44, subject: 'Toán học', status: 'active' },
    { id: 'C07', name: '10B5', studentCount: 39, subject: 'Hóa học', status: 'active' },
    { id: 'C08', name: '12A2', studentCount: 41, subject: 'Toán học', status: 'active' },
    { id: 'C09', name: '11C4', studentCount: 37, subject: 'Toán học', status: 'active' },
    { id: 'C10', name: '10A1', studentCount: 43, subject: 'Vật lý', status: 'active' },
    { id: 'C11', name: '12B1', studentCount: 40, subject: 'Toán học', status: 'active' },
    { id: 'C12', name: '11D2', studentCount: 36, subject: 'Toán học', status: 'active' },
  ];

  // 2. Logic Phân trang
  const totalPages = Math.ceil(allClasses.length / classesPerPage);
  const indexOfLastClass = currentPage * classesPerPage;
  const indexOfFirstClass = indexOfLastClass - classesPerPage;
  const currentClasses = allClasses.slice(indexOfFirstClass, indexOfLastClass);

  return (
    <div className="space-y-8">
      {/* Grid Danh sách lớp */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {currentClasses.map((cls) => (
          <div 
            key={cls.id}
            onClick={() => onSelectClass(cls.name)}
            className="bg-white p-6 rounded-xl border border-gray-100 shadow-sm hover:shadow-md hover:border-indigo-300 transition-all cursor-pointer group flex flex-col justify-between"
          >
            <div>
              <div className="flex justify-between items-start mb-4">
                <div className="p-3 bg-indigo-50 rounded-lg text-indigo-600 group-hover:bg-indigo-600 group-hover:text-white transition-colors">
                  <BookOpen size={24} />
                </div>
                <span className="text-[10px] font-bold uppercase tracking-wider bg-green-100 text-green-700 px-2 py-1 rounded">
                  {cls.status === 'active' ? 'Đang hoạt động' : 'Đã kết thúc'}
                </span>
              </div>
              <h3 className="text-xl font-bold text-gray-800 mb-1">Lớp {cls.name}</h3>
              <p className="text-gray-500 text-sm mb-4">Môn: {cls.subject}</p>
            </div>

            <div className="flex items-center justify-between pt-4 border-t border-gray-50 text-sm text-gray-600">
              <div className="flex items-center gap-1 font-medium text-gray-700">
                <Users size={16} className="text-gray-400" />
                <span>{cls.studentCount} Học sinh</span>
              </div>
              <div className="flex items-center text-indigo-600 font-bold group-hover:translate-x-1 transition-transform">
                Chi tiết <ChevronRight size={16} />
              </div>
            </div>
          </div>
        ))}
      </div>

      {/* 3. Pagination UI */}
      <div className="flex items-center justify-between bg-white px-6 py-4 rounded-xl border border-gray-100 shadow-sm">
        <p className="text-sm text-gray-500">
          Hiển thị <span className="font-semibold text-gray-800">{indexOfFirstClass + 1}-{Math.min(indexOfLastClass, allClasses.length)}</span> trên <span className="font-semibold text-gray-800">{allClasses.length}</span> lớp học
        </p>
        
        <div className="flex items-center gap-2">
          <button
            onClick={() => setCurrentPage(prev => Math.max(prev - 1, 1))}
            disabled={currentPage === 1}
            className="p-2 border border-gray-200 rounded-lg hover:bg-gray-50 disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
          >
            <ChevronLeft size={20} />
          </button>

          {/* Hiển thị số trang */}
          {[...Array(totalPages)].map((_, index) => (
            <button
              key={index + 1}
              onClick={() => setCurrentPage(index + 1)}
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
            disabled={currentPage === totalPages}
            className="p-2 border border-gray-200 rounded-lg hover:bg-gray-50 disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
          >
            <ChevronRight size={20} />
          </button>
        </div>
      </div>
    </div>
  );
};

export default ClassList;