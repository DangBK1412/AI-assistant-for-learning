import React, { useState } from 'react';
import { GraduationCap, Plus, LayoutGrid, Info ,Settings} from 'lucide-react';
import ClassList from '../components/StudentManagement/ClassList';
import CreateClassModal from '../components/StudentManagement/CreateClassModal';
import ClassDetailView from '../components/StudentManagement/ClassDetailView';
import StudentDetailView from '../components/StudentManagement/StudentDetailView';
import DifficultTopicsCard from '../components/Report/DifficultTopicsCard';
import { academicService } from '../services/academic';
import AIConfigModal from '../components/AIConfigModal';

const StudentManagement: React.FC = () => {
  const [viewState, setViewState] = useState<{
    classId: number | null;
    className: string;
    studentId: string | null;
    full_name: string;
  }>({ classId: null, className: "", studentId: null, full_name: "" });

  const [isModalOpen, setIsModalOpen] = useState(false);
  const [isCreating, setIsCreating] = useState(false);

  const [isAIConfigOpen, setIsAIConfigOpen] = useState(false);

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

  if (viewState.classId) {
    return (
      <div className="bg-gray-50 min-h-screen">
        <div className="p-8 space-y-8">
          <div className="flex items-center justify-between mb-6">
            <div className="flex items-center gap-3">
               <div className="p-2 bg-indigo-100 rounded-lg text-indigo-600">
                  <LayoutGrid size={24} />
               </div>
               <div>
                  <h1 className="text-2xl font-bold text-gray-800">Lớp {viewState.className}</h1>
                  <p className="text-gray-500 text-sm">Quản lý danh sách và phân tích học tập</p>
               </div>
            </div>
            <button 
              onClick={() => setIsAIConfigOpen(true)}
              className="flex items-center gap-2 bg-gradient-to-r from-emerald-500 to-emerald-600 hover:from-emerald-600 hover:to-emerald-700 text-white px-4 py-2 rounded-lg font-semibold transition-all shadow-md active:scale-95"
              title="Cấu hình AI cho lớp"
            >
              <Settings size={18} />
              <span>Cấu hình AI</span>
            </button>
          </div>

          <div className="grid grid-cols-1 xl:grid-cols-3 gap-8">
            <div className="xl:col-span-2">
              <ClassDetailView 
                classId={viewState.classId} 
                className={viewState.className} 
                onBack={handleBackToClasses} 
                onSelectStudent={handleSelectStudent}
              />
            </div>

            <div className="xl:col-span-1 space-y-6">
              <div className="sticky top-8">
                <DifficultTopicsCard 
                  mode="class" 
                  filterId={viewState.classId} 
                  title={`Chủ đề khó nhất - ${viewState.className}`}
                />
                
                <div className="mt-4 p-4 bg-blue-50 border border-blue-100 rounded-xl flex gap-3 text-blue-700 shadow-sm">
                  <Info size={20} className="shrink-0" />
                  <p className="text-xs leading-relaxed">
                    Dữ liệu được tổng hợp dựa trên các lỗi sai (Mistake Logs) của học sinh trong lớp <b>{viewState.className}</b>.
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
        <AIConfigModal 
          isOpen={isAIConfigOpen}
          onClose={() => setIsAIConfigOpen(false)}
          classId={viewState.classId}
          userRole="teacher" // Mặc định ở view quản lý lớp là teacher
        />
      </div>
    );
  }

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