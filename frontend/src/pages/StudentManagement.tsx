import React, { useState } from 'react';
import ClassList from '../components/StudentManagement/ClassList';
import StudentList from '../components/StudentManagement/StudentList';
import ChatHistory from '../components/Chat/ChatHistory';
import StudentProgressChart from '../components/StudentManagement/StudentProgressChart';
import { ArrowLeft, GraduationCap, Plus, X } from 'lucide-react';

/* =======================
   MODAL COMPONENT
======================= */
const CreateClassModal = ({ isOpen, onClose, onSubmit }: { 
  isOpen: boolean; 
  onClose: () => void; 
  onSubmit: (data: any) => void 
}) => {
  const [formData, setFormData] = useState({
    ClassName: '',
    GradeLevel: 9,
    TeacherID: 2,
    SemesterID: 1
  });

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center bg-black/50 backdrop-blur-sm p-4">
      <div className="bg-white rounded-2xl shadow-xl w-full max-w-md overflow-hidden animate-in fade-in zoom-in duration-200">
        <div className="flex items-center justify-between p-6 border-b">
          <h3 className="text-xl font-bold text-gray-800">Tạo lớp học mới</h3>
          <button onClick={onClose} className="p-2 hover:bg-gray-100 rounded-full transition-colors">
            <X size={20} className="text-gray-500" />
          </button>
        </div>

        <form className="p-6 space-y-4" onSubmit={(e) => {
          e.preventDefault();
          onSubmit(formData);
        }}>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Tên lớp</label>
            <input
              type="text"
              required
              placeholder="Ví dụ: 9A1, 10B2..."
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 outline-none"
              onChange={(e) => setFormData({...formData, ClassName: e.target.value})}
            />
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Khối</label>
              <select 
                className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 outline-none"
                value={formData.GradeLevel}
                onChange={(e) => setFormData({...formData, GradeLevel: parseInt(e.target.value)})}
              >
                {[6, 7, 8, 9, 10, 11, 12].map(g => <option key={g} value={g}>Khối {g}</option>)}
              </select>
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Học kỳ</label>
              <select 
                className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 outline-none"
                value={formData.SemesterID}
                onChange={(e) => setFormData({...formData, SemesterID: parseInt(e.target.value)})}
              >
                <option value={1}>Học kỳ 1</option>
                <option value={2}>Học kỳ 2</option>
              </select>
            </div>
          </div>

          <div className="pt-4 flex gap-3">
            <button
              type="button"
              onClick={onClose}
              className="flex-1 px-4 py-2 border border-gray-300 text-gray-700 rounded-lg font-medium hover:bg-gray-50 transition-colors"
            >
              Hủy
            </button>
            <button
              type="submit"
              className="flex-1 px-4 py-2 bg-indigo-600 text-white rounded-lg font-medium hover:bg-indigo-700 transition-colors shadow-md shadow-indigo-200"
            >
              Tạo lớp
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

/* =======================
   MAIN COMPONENT
======================= */
const StudentManagement: React.FC = () => {
  const [selectedClass, setSelectedClass] = useState<string | null>(null);
  const [selectedStudentId, setSelectedStudentId] = useState<string | null>(null);
  const [isModalOpen, setIsModalOpen] = useState(false);

  const handleBack = () => {
    if (selectedStudentId) {
      setSelectedStudentId(null);
    } else if (selectedClass) {
      setSelectedClass(null);
    }
  };

  const handleCreateClass = (data: any) => {
    console.log("Dữ liệu gửi lên API:", data);
    // Ở đây bạn gọi API: axios.post('/api/classes', data)
    alert(`Đã tạo lớp ${data.ClassName} thành công!`);
    setIsModalOpen(false);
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
      <div className="mb-8 flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h2 className="text-2xl font-bold text-gray-800 flex items-center gap-2">
            <GraduationCap className="text-indigo-600" /> Quản lý Lớp học
          </h2>
          <p className="text-gray-500">Chọn một lớp để quản lý tiến độ học sinh</p>
        </div>
        
        <button 
          onClick={() => setIsModalOpen(true)}
          className="flex items-center justify-center gap-2 bg-indigo-600 text-white px-5 py-2.5 rounded-xl font-semibold hover:bg-indigo-700 transition-all shadow-lg shadow-indigo-100 active:scale-95"
        >
          <Plus size={20} />
          Tạo lớp mới
        </button>
      </div>

      <ClassList onSelectClass={(className) => setSelectedClass(className)} />

      {/* MODAL */}
      <CreateClassModal 
        isOpen={isModalOpen} 
        onClose={() => setIsModalOpen(false)} 
        onSubmit={handleCreateClass}
      />
    </div>
  );
};

export default StudentManagement;