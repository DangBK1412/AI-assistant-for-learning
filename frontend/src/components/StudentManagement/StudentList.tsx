import React, { useState, useRef } from 'react';
import { 
  ChevronLeft, 
  ChevronRight, 
  Eye, 
  UserPlus, 
  Upload, 
  FileSpreadsheet, 
  X,
  FileText
} from 'lucide-react';

/* =======================
   MODAL: ADD STUDENT
======================= */
const AddStudentModal = ({ isOpen, onClose, classId }: { 
  isOpen: boolean; 
  onClose: () => void;
  classId: string;
}) => {
  const [uploadType, setUploadType] = useState<'csv' | 'excel'>('csv');
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  if (!isOpen) return null;

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files[0]) {
      setSelectedFile(e.target.files[0]);
    }
  };

  const handleSubmit = (e: React.SyntheticEvent) => {
    e.preventDefault();
    if (!selectedFile) return alert("Vui lòng chọn file!");

    const formData = new FormData();
    formData.append('file', selectedFile);
    formData.append('class_id', classId);

    console.log("Submitting:", {
      type: uploadType,
      file: selectedFile.name,
      class_id: classId
    });

    alert(`Đã gửi file ${selectedFile.name} xử lý cho lớp ${classId}`);
    onClose();
  };

  return (
    <div className="fixed inset-0 z-[70] flex items-center justify-center bg-black/50 backdrop-blur-sm p-4">
      <div className="bg-white rounded-2xl shadow-xl w-full max-w-md overflow-hidden animate-in fade-in zoom-in duration-200">
        <div className="flex items-center justify-between p-5 border-b">
          <h3 className="text-lg font-bold text-gray-800 flex items-center gap-2">
            <UserPlus size={20} className="text-indigo-600" /> Thêm học sinh vào lớp
          </h3>
          <button onClick={onClose} className="p-2 hover:bg-gray-100 rounded-full transition-colors">
            <X size={20} className="text-gray-400" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-6 space-y-6">
          {/* file type select */}
          <div className="flex p-1 bg-gray-100 rounded-xl">
            <button
              type="button"
              onClick={() => { setUploadType('csv'); setSelectedFile(null); }}
              className={`flex-1 flex items-center justify-center gap-2 py-2 text-sm font-medium rounded-lg transition-all ${
                uploadType === 'csv' ? 'bg-white text-indigo-600 shadow-sm' : 'text-gray-500 hover:text-gray-700'
              }`}
            >
              <FileText size={16} /> CSV
            </button>
            <button
              type="button"
              onClick={() => { setUploadType('excel'); setSelectedFile(null); }}
              className={`flex-1 flex items-center justify-center gap-2 py-2 text-sm font-medium rounded-lg transition-all ${
                uploadType === 'excel' ? 'bg-white text-green-600 shadow-sm' : 'text-gray-500 hover:text-gray-700'
              }`}
            >
              <FileSpreadsheet size={16} /> Excel (XLSX)
            </button>
          </div>

          {/* Upload */}
          <div 
            onClick={() => fileInputRef.current?.click()}
            className="border-2 border-dashed border-gray-200 rounded-2xl p-8 flex flex-col items-center justify-center bg-gray-50 hover:bg-indigo-50/50 hover:border-indigo-200 cursor-pointer transition-all group"
          >
            <input 
              type="file" 
              ref={fileInputRef} 
              hidden 
              accept={uploadType === 'csv' ? '.csv' : '.xlsx'} 
              onChange={handleFileChange}
            />
            <div className="w-12 h-12 bg-white rounded-full flex items-center justify-center shadow-sm mb-3 group-hover:scale-110 transition-transform">
              <Upload size={24} className={uploadType === 'csv' ? 'text-indigo-500' : 'text-green-500'} />
            </div>
            {selectedFile ? (
              <p className="text-sm font-medium text-gray-800">{selectedFile.name}</p>
            ) : (
              <div className="text-center">
                <p className="text-sm font-medium text-gray-700">Nhấn để tải file lên</p>
                <p className="text-xs text-gray-400 mt-1">Định dạng: {uploadType === 'csv' ? '.csv' : '.xlsx'}</p>
              </div>
            )}
          </div>

          <div className="flex gap-3">
            <button
              type="button"
              onClick={onClose}
              className="flex-1 px-4 py-2.5 border border-gray-200 text-gray-600 rounded-xl font-semibold hover:bg-gray-50 transition-colors"
            >
              Hủy
            </button>
            <button
              type="submit"
              disabled={!selectedFile}
              className="flex-1 px-4 py-2.5 bg-indigo-600 text-white rounded-xl font-semibold hover:bg-indigo-700 transition-colors shadow-lg shadow-indigo-100 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Xác nhận thêm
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
const StudentList: React.FC<{ onSelectStudent: (id: string) => void }> = ({ onSelectStudent }) => {
  const [currentPage, setCurrentPage] = useState(1);
  const [isAddModalOpen, setIsAddModalOpen] = useState(false);
  const studentsPerPage = 5;

  // Mock data student
  const students = Array.from({ length: 12 }, (_, i) => ({
    id: `HS00${i + 1}`,
    name: i % 2 === 0 ? `Nguyễn Văn ${String.fromCharCode(65 + i)}` : `Trần Thị ${String.fromCharCode(66 + i)}`,
    class: '12A1',
    lastActive: '2 giờ trước'
  }));

  const totalPages = Math.ceil(students.length / studentsPerPage);
  const currentStudents = students.slice((currentPage - 1) * studentsPerPage, currentPage * studentsPerPage);

  return (
    <div className="space-y-4">
      {/* Header Table & Action */}
      <div className="flex justify-end">
        <button 
          onClick={() => setIsAddModalOpen(true)}
          className="flex items-center gap-2 bg-white text-indigo-600 border border-indigo-200 px-4 py-2 rounded-xl text-sm font-bold hover:bg-indigo-50 transition-all shadow-sm active:scale-95"
        >
          <UserPlus size={18} />
          Thêm học sinh
        </button>
      </div>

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
              className="p-1 border rounded disabled:opacity-30 hover:bg-white transition"
            ><ChevronLeft size={20}/></button>
            <button 
              disabled={currentPage === totalPages}
              onClick={() => setCurrentPage(prev => prev + 1)}
              className="p-1 border rounded disabled:opacity-30 hover:bg-white transition"
            ><ChevronRight size={20}/></button>
          </div>
        </div>
      </div>

      {/* MODAL Add students */}
      <AddStudentModal 
        isOpen={isAddModalOpen} 
        onClose={() => setIsAddModalOpen(false)} 
        classId="12A1" // Có thể truyền từ props nếu cần động
      />
    </div>
  );
};

export default StudentList;