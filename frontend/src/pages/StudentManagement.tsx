import React, { useState } from 'react';
import ClassList from '../components/StudentManagement/ClassList';
import StudentList from '../components/StudentManagement/StudentList';
import ChatHistory from '../components/Chat/ChatHistory';
import StudentProgressChart from '../components/StudentManagement/StudentProgressChart';
import { ArrowLeft, GraduationCap } from 'lucide-react';

const StudentManagement: React.FC = () => {
  const [selectedClass, setSelectedClass] = useState<string | null>(null);
  const [selectedStudentId, setSelectedStudentId] = useState<string | null>(null);

  // Xử lý quay lại
  const handleBack = () => {
    if (selectedStudentId) {
      setSelectedStudentId(null); // Từ chi tiết HS quay về danh sách lớp
    } else if (selectedClass) {
      setSelectedClass(null); // Từ danh sách lớp quay về danh sách khối/tổng
    }
  };

  // 1. GIAO DIỆN CHI TIẾT HỌC SINH
  if (selectedStudentId) {
    return (
      <div className="p-8 bg-gray-50 min-h-screen">
        <button onClick={handleBack} className="flex items-center gap-2 text-indigo-600 mb-6 hover:underline font-medium">
          <ArrowLeft size={20} /> Quay lại danh sách lớp {selectedClass}
        </button>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="lg:col-span-1 space-y-6">
            <div className="bg-white p-6 rounded-xl shadow-sm border border-gray-100">
              <div className="w-20 h-20 bg-indigo-100 rounded-full mx-auto mb-4 flex items-center justify-center text-2xl font-bold text-indigo-600">HS</div>
              <h2 className="text-center text-xl font-bold text-gray-800">Nguyễn Văn An</h2>
              <p className="text-center text-gray-500 text-sm">ID: {selectedStudentId} | Lớp: {selectedClass}</p>
            </div>
            <ChatHistory />
          </div>
          <div className="lg:col-span-2 space-y-6">
            <StudentProgressChart />
            <div className="bg-white p-6 rounded-xl border border-gray-100">
               <h3 className="font-bold mb-2">Đánh giá của AI</h3>
               <p className="text-sm text-gray-600">Học sinh đang cải thiện tốt kỹ năng giải bài tập...</p>
            </div>
          </div>
        </div>
      </div>
    );
  }

  // 2. GIAO DIỆN DANH SÁCH HỌC SINH TRONG LỚP
  if (selectedClass) {
    return (
      <div className="p-8 bg-gray-50 min-h-screen">
        <div className="flex items-center justify-between mb-6">
          <button onClick={handleBack} className="flex items-center gap-2 text-indigo-600 hover:underline font-medium">
            <ArrowLeft size={20} /> Quay lại danh sách lớp học
          </button>
          <div className="text-right">
            <h2 className="text-2xl font-bold text-gray-800">Lớp {selectedClass}</h2>
            <p className="text-sm text-gray-500">Danh sách học sinh niên khóa 2025-2026</p>
          </div>
        </div>
        <StudentList onSelectStudent={(id) => setSelectedStudentId(id)} />
      </div>
    );
  }

  // 3. GIAO DIỆN DANH SÁCH LỚP (MẶC ĐỊNH)
  return (
    <div className="p-8 bg-gray-50 min-h-screen">
      <div className="mb-8">
        <h2 className="text-2xl font-bold text-gray-800 flex items-center gap-2">
          <GraduationCap className="text-indigo-600" /> Quản lý Lớp học
        </h2>
        <p className="text-gray-500">Chọn một lớp để quản lý tiến độ học sinh</p>
      </div>
      <ClassList onSelectClass={(className) => setSelectedClass(className)} />
    </div>
  );
};

export default StudentManagement;