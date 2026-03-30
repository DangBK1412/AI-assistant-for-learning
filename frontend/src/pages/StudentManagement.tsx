import React, { useState } from 'react';
import { GraduationCap, Plus } from 'lucide-react';
import ClassList from '../components/StudentManagement/ClassList';
import CreateClassModal from '../components/StudentManagement/CreateClassModal';
import ClassDetailView from '../components/StudentManagement/ClassDetailView';
import StudentDetailView from '../components/StudentManagement/StudentDetailView';
import { academicService } from '../services/academic';

const StudentManagement: React.FC = () => {
  const [viewState, setViewState] = useState<{
    classId: number | null;
    className: string;
    studentId: string | null;
    full_name: string;
  }>({ classId: null, className: "", studentId: null, full_name: "" });

  const [isModalOpen, setIsModalOpen] = useState(false);
  const [isCreating, setIsCreating] = useState(false);

  // Handlers
  const handleSelectClass = (id: number, name: string) => 
    setViewState({ ...viewState, classId: id, className: name });

  const handleSelectStudent = (id: string, full_name: string) => 
    setViewState({ ...viewState, studentId: id , full_name : full_name });

  const handleBackToClasses = () => 
    setViewState({ classId: null, className: "", studentId: null, full_name: "" });

  const handleBackToStudents = () => 
    setViewState({ ...viewState, studentId: null, full_name: "" });

  const handleCreateClass = async (data: { className: string; gradeLevel: number }) => {
    setIsCreating(true);
    try {
      await academicService.createClassroom(data);
      setIsModalOpen(false);
      window.location.reload(); 
    } catch (error: any) {
      alert(error.response?.data?.error || "Lỗi tạo lớp");
    } finally {
      setIsCreating(false);
    }
  };

  // 1. Màn hình Chi tiết học sinh
  if (viewState.studentId) {
    return (
      <StudentDetailView 
        studentId={viewState.studentId}
        full_name={viewState.full_name}
        className={viewState.className} 
        onBack={handleBackToStudents} 
      />
    );
  }

  // 2. Màn hình Danh sách học sinh trong lớp
  if (viewState.classId) {
    return (
      <ClassDetailView 
        classId={viewState.classId} 
        className={viewState.className} 
        onBack={handleBackToClasses} 
        onSelectStudent={handleSelectStudent}
      />
    );
  }

  // 3. Màn hình mặc định: Danh sách lớp học
  return (
    <div className="p-8 bg-gray-50 min-h-screen">
      <div className="mb-8 flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h2 className="text-2xl font-bold text-gray-800 flex items-center gap-2">
            <GraduationCap className="text-indigo-600" /> Quản lý Lớp học
          </h2>
          <p className="text-gray-500 text-sm">Theo dõi tiến độ học tập theo từng đơn vị lớp</p>
        </div>
        <button 
          onClick={() => setIsModalOpen(true)}
          className="flex items-center justify-center gap-2 bg-indigo-600 text-white px-5 py-2.5 rounded-xl font-semibold hover:bg-indigo-700 transition-all shadow-lg active:scale-95"
        >
          <Plus size={20} /> Tạo lớp mới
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