import React from 'react';
import { ArrowLeft } from 'lucide-react';
import StudentList from './StudentList';

interface ClassDetailViewProps {
  classId: number;
  className: string;
  onBack: () => void;
  onSelectStudent: (id: string, full_name: string) => void;
}

const ClassDetailView: React.FC<ClassDetailViewProps> = ({ classId, className, onBack, onSelectStudent }) => {
  return (
    <div className="p-8 bg-gray-50 min-h-screen">
      <div className="flex items-center justify-between mb-6">
        <button onClick={onBack} className="flex items-center gap-2 text-indigo-600 hover:underline font-medium">
          <ArrowLeft size={20} /> Quay lại danh sách lớp học
        </button>
        {/* <div className="text-right">
          <h2 className="text-2xl font-bold text-gray-800">Lớp {className}</h2>
          <p className="text-sm text-gray-500">Quản lý thành viên & Tiến độ</p>
        </div> */}
      </div>
      
      <div className="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden">
        <StudentList 
          classId={classId} 
          className={className} 
          onSelectStudent={onSelectStudent} 
        />
      </div>
    </div>
  );
};

export default ClassDetailView;