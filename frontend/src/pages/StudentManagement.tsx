import React, { useState } from 'react';
import ClassList from '../components/StudentManagement/ClassList';
import StudentList from '../components/StudentManagement/StudentList';
import ChatHistory from '../components/Chat/ChatHistory';
import StudentProgressChart from '../components/StudentManagement/StudentProgressChart';
import { ArrowLeft, GraduationCap, Plus, X, Loader2 } from 'lucide-react';
import { academicService } from '../services/academic';

/* =======================
    MODAL COMPONENT
======================= */
const CreateClassModal = ({ isOpen, onClose, onSubmit, isLoading }: { 
  isOpen: boolean; 
  onClose: () => void; 
  onSubmit: (data: { className: string; gradeLevel: number }) => void;
  isLoading: boolean;
}) => {
  const [formData, setFormData] = useState({
    className: '',
    gradeLevel: 9,
  });

  if (!isOpen) return null;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onSubmit(formData);
  };

  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center bg-black/50 backdrop-blur-sm p-4">
      <div className="bg-white rounded-2xl shadow-xl w-full max-w-md overflow-hidden animate-in fade-in zoom-in duration-200">
        <div className="flex items-center justify-between p-6 border-b">
          <h3 className="text-xl font-bold text-gray-800">Tạo lớp học mới</h3>
          <button onClick={onClose} className="p-2 hover:bg-gray-100 rounded-full transition-colors">
            <X size={20} className="text-gray-500" />
          </button>
        </div>

        <form className="p-6 space-y-4" onSubmit={handleSubmit}>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Tên lớp</label>
            <input
              type="text"
              required
              disabled={isLoading}
              placeholder="Ví dụ: 9A1, 8B2..."
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 outline-none disabled:bg-gray-50 transition-all"
              value={formData.className}
              onChange={(e) => setFormData({...formData, className: e.target.value})}
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Khối lớp (THCS)</label>
            <select 
              disabled={isLoading}
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 outline-none bg-white cursor-pointer"
              value={formData.gradeLevel}
              onChange={(e) => setFormData({...formData, gradeLevel: parseInt(e.target.value)})}
            >
              {[6, 7, 8, 9].map(g => <option key={g} value={g}>Khối {g}</option>)}
            </select>
            <p className="mt-2 text-xs text-gray-400 italic">
              * Hệ thống sẽ tự động gán vào học kỳ đang hoạt động.
            </p>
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
              disabled={isLoading || !formData.className.trim()}
              className="flex-1 px-4 py-2 bg-indigo-600 text-white rounded-lg font-medium hover:bg-indigo-700 transition-colors shadow-md shadow-indigo-200 flex items-center justify-center gap-2 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {isLoading ? <Loader2 size={18} className="animate-spin" /> : <Plus size={18} />}
              {isLoading ? 'Đang tạo...' : 'Tạo lớp'}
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
  const [selectedClassId, setSelectedClassId] = useState<number | null>(null);
  const [selectedClassName, setSelectedClassName] = useState<string>("");
  const [selectedStudentId, setSelectedStudentId] = useState<string | null>(null);
  
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [isCreating, setIsCreating] = useState(false);

  const handleBack = () => {
    if (selectedStudentId) {
      setSelectedStudentId(null);
    } else if (selectedClassId) {
      setSelectedClassId(null);
      setSelectedClassName("");
    }
  };

  const handleSelectClass = (id: number, name: string) => {
    setSelectedClassId(id);
    setSelectedClassName(name);
  };

  const handleCreateClass = async (data: { className: string; gradeLevel: number }) => {
    setIsCreating(true);
    try {
      await academicService.createClassroom(data);
      alert(`Đã tạo lớp ${data.className} thành công!`);
      setIsModalOpen(false);
      // Thay vì reload, bạn nên dùng một state để trigger re-fetch ClassList
      // Ở đây dùng reload để nhanh chóng đồng bộ
      window.location.reload(); 
    } catch (error: any) {
      const errMsg = error.response?.data?.error || "Không thể tạo lớp học. Vui lòng kiểm tra lại.";
      alert(errMsg);
    } finally {
      setIsCreating(false);
    }
  };

  // 1. GIAO DIỆN CHI TIẾT HỌC SINH
  if (selectedStudentId) {
    return (
      <div className="p-8 bg-gray-50 min-h-screen">
        <button onClick={handleBack} className="flex items-center gap-2 text-indigo-600 mb-6 hover:underline font-medium">
          <ArrowLeft size={20} /> Quay lại danh sách lớp {selectedClassName}
        </button>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="lg:col-span-1 space-y-6">
            <div className="bg-white p-6 rounded-xl shadow-sm border border-gray-100">
              <div className="w-20 h-20 bg-indigo-100 rounded-full mx-auto mb-4 flex items-center justify-center text-2xl font-bold text-indigo-600">HS</div>
              <h2 className="text-center text-xl font-bold text-gray-800">Nguyễn Văn An</h2>
              <p className="text-center text-gray-500 text-sm">ID: {selectedStudentId} | Lớp: {selectedClassName}</p>
            </div>
            <ChatHistory />
          </div>
          <div className="lg:col-span-2 space-y-6">
            <StudentProgressChart />
            <div className="bg-white p-6 rounded-xl border border-gray-100">
                <h3 className="font-bold mb-2 text-gray-800">Đánh giá của AI</h3>
                <p className="text-sm text-gray-600 italic">"Học sinh đang cải thiện tốt kỹ năng giải bài tập logic, tuy nhiên cần chú trọng thêm phần hình học không gian."</p>
            </div>
          </div>
        </div>
      </div>
    );
  }

  // 2. GIAO DIỆN DANH SÁCH HỌC SINH TRONG LỚP
  if (selectedClassId) {
    return (
      <div className="p-8 bg-gray-50 min-h-screen">
        <div className="flex items-center justify-between mb-6">
          <button onClick={handleBack} className="flex items-center gap-2 text-indigo-600 hover:underline font-medium">
            <ArrowLeft size={20} /> Quay lại danh sách lớp học
          </button>
          <div className="text-right">
            <h2 className="text-2xl font-bold text-gray-800">Lớp {selectedClassName}</h2>
            <p className="text-sm text-gray-500">Quản lý thành viên & Tiến độ</p>
          </div>
        </div>
        <StudentList 
            classId={selectedClassId} 
            className={selectedClassName} 
            onSelectStudent={(id) => setSelectedStudentId(id)} 
        />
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
          <p className="text-gray-500 text-sm">Chọn một lớp để bắt đầu theo dõi tiến độ học tập</p>
        </div>
        
        <button 
          onClick={() => setIsModalOpen(true)}
          className="flex items-center justify-center gap-2 bg-indigo-600 text-white px-5 py-2.5 rounded-xl font-semibold hover:bg-indigo-700 transition-all shadow-lg shadow-indigo-100 active:scale-95"
        >
          <Plus size={20} />
          Tạo lớp mới
        </button>
      </div>

      <ClassList onSelectClass={handleSelectClass} />

      <CreateClassModal 
        isOpen={isModalOpen} 
        isLoading={isCreating}
        onClose={() => setIsModalOpen(false)} 
        onSubmit={handleCreateClass}
      />
    </div>
  );
};

export default StudentManagement;