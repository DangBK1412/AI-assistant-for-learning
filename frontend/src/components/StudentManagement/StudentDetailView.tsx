import React from 'react';
import { ArrowLeft, User, BrainCircuit } from 'lucide-react'; // Thêm icon BrainCircuit cho AI
import ChatHistory from '../Chat/ChatHistory';
import StudentProgressChart from './StudentProgressChart';

interface StudentDetailViewProps {
  studentId: string;
  full_name: string;
  className: string;
  onBack: () => void;
}

/**
 * Hàm Helper lấy chữ cái viết tắt của tên học sinh.
 * Lấy 2 chữ cái đầu tiên của từ cuối cùng trong tên đầy đủ.
 * Ex: "Nguyễn Văn An" -> "AN" -> lấy "A"
 */
const getInitials = (name: string): string => {
  if (!name || name.trim() === "") return "?";
  
  const parts = name.trim().split(" ");
  const lastName = parts[parts.length - 1]; // get last word as last name

  if (lastName.length >= 1) {
    // return 2 characters of last name, if available
    return lastName.charAt(0).toUpperCase(); 
  }
  
  return "?";
};

const StudentDetailView: React.FC<StudentDetailViewProps> = ({ studentId, full_name, className, onBack }) => {
  const initials = getInitials(full_name);

  return (
    <div className="p-8 bg-gray-50 min-h-screen">
      <button onClick={onBack} className="flex items-center gap-2 text-indigo-600 mb-6 hover:underline font-medium">
        <ArrowLeft size={20} /> Quay lại danh sách lớp {className}
      </button>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Cột trái: Thông tin cá nhân & Chat */}
        <div className="lg:col-span-1 space-y-6">
          <div className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 flex flex-col items-center">
            {/* AVATAR DẠNG CHỮ CÁI VIẾT TẮT */}
            <div className="w-24 h-24 bg-gradient-to-br from-indigo-100 to-indigo-200 rounded-full mb-5 flex items-center justify-center text-4xl font-extrabold text-indigo-700 shadow-inner border-2 border-white">
              {initials}
            </div>
            
            <h2 className="text-center text-2xl font-bold text-gray-900 leading-tight">{full_name}</h2>
            
            <div className="mt-2 flex items-center gap-2 px-3 py-1 bg-gray-100 rounded-full text-sm text-gray-600 border">
                <User size={15} className="text-gray-400" />
                <span>ID: {studentId}</span>
                <span className="text-gray-300">|</span>
                <span>Lớp: {className}</span>
            </div>
          </div>
          <ChatHistory studentId={studentId} />
        </div>

        {/* Cột phải: Biểu đồ & AI Insight */}
        <div className="lg:col-span-2 space-y-6">
          <StudentProgressChart />
          
          <div className="bg-white p-6 rounded-xl border border-gray-100 shadow-sm">
            <h3 className="font-bold mb-4 text-gray-900 flex items-center gap-2.5">
              <BrainCircuit className="text-emerald-500" size={22} />
              Phân tích Tiến độ từ AI
            </h3>
            <div className="bg-emerald-50 p-5 rounded-xl border border-emerald-100">
              <p className="text-sm text-emerald-900 leading-relaxed italic">
                "Dựa trên dữ liệu hội thoại, {full_name} đang cải thiện tốt kỹ năng giải bài tập logic, tuy nhiên cần chú trọng thêm phần hình học không gian. Tốc độ phản hồi bài tập đạt mức khá."
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default StudentDetailView;