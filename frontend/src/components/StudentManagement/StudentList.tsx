import React, { useState } from 'react';
import { ChevronLeft, ChevronRight, Eye } from 'lucide-react';

const StudentList: React.FC<{ onSelectStudent: (id: string) => void }> = ({ onSelectStudent }) => {
  const [currentPage, setCurrentPage] = useState(1);
  const studentsPerPage = 5;

  // Mock data danh sách học sinh
  const students = Array.from({ length: 12 }, (_, i) => ({
    id: `HS00${i + 1}`,
    name: i % 2 === 0 ? `Nguyễn Văn ${String.fromCharCode(65 + i)}` : `Trần Thị ${String.fromCharCode(66 + i)}`,
    class: '12A1',
    lastActive: '2 giờ trước'
  }));

  const totalPages = Math.ceil(students.length / studentsPerPage);
  const currentStudents = students.slice((currentPage - 1) * studentsPerPage, currentPage * studentsPerPage);

  return (
    <div className="bg-white rounded-xl shadow-sm border border-gray-100 overflow-hidden">
      <table className="w-full text-left text-sm">
        <thead className="bg-gray-50 text-gray-500 uppercase text-xs font-semibold">
          <tr>
            <th className="px-6 py-4">Mã HS</th>
            <th className="px-6 py-4">Họ và Tên</th>
            <th className="px-6 py-4">Lớp</th>
            <th className="px-6 py-4">Hoạt động cuối</th>
            <th className="px-6 py-4 text-center">Thao tác</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-gray-100">
          {currentStudents.map((s) => (
            <tr key={s.id} className="hover:bg-indigo-50/30 transition">
              <td className="px-6 py-4 font-medium">{s.id}</td>
              <td className="px-6 py-4">{s.name}</td>
              <td className="px-6 py-4">{s.class}</td>
              <td className="px-6 py-4 text-gray-500">{s.lastActive}</td>
              <td className="px-6 py-4 text-center">
                <button 
                  onClick={() => onSelectStudent(s.id)}
                  className="p-2 text-indigo-600 hover:bg-indigo-100 rounded-full transition"
                >
                  <Eye size={18} />
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {/* Pagination Controls */}
      <div className="px-6 py-4 bg-gray-50 border-t flex justify-between items-center">
        <span className="text-xs text-gray-500">Trang {currentPage} / {totalPages}</span>
        <div className="flex gap-2">
          <button 
            disabled={currentPage === 1}
            onClick={() => setCurrentPage(prev => prev - 1)}
            className="p-1 border rounded disabled:opacity-30"
          ><ChevronLeft size={20}/></button>
          <button 
            disabled={currentPage === totalPages}
            onClick={() => setCurrentPage(prev => prev + 1)}
            className="p-1 border rounded disabled:opacity-30"
          ><ChevronRight size={20}/></button>
        </div>
      </div>
    </div>
  );
};

export default StudentList;