import React, { useState, useRef, useEffect, useCallback } from 'react';
import { 
  ChevronLeft, 
  ChevronRight, 
  Eye, 
  UserPlus, 
  Upload, 
  FileSpreadsheet, 
  X,
  FileText,
  Loader2
} from 'lucide-react';
import { authService } from '../../services/auth';
import { academicService, type Student} from '../../services/academic';

/* =======================
    MODAL: ADD STUDENT (BULK REGISTER)
======================= */
const AddStudentModal = ({ isOpen, onClose, classId, className }: { 
  isOpen: boolean; 
  onClose: () => void;
  classId: number; // Để đồng nhất là number
  className?: string;
}) => {
  const [uploadType, setUploadType] = useState<'csv' | 'excel'>('csv');
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  if (!isOpen) return null;

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files[0]) {
      setSelectedFile(e.target.files[0]);
    }
  };

  const handleDownloadResult = (blob: Blob, type: 'csv' | 'xlsx') => {
    const url = window.URL.createObjectURL(new Blob([blob]));
    const link = document.createElement("a");
    link.href = url;
    link.setAttribute("download", `ket_qua_dang_ky_${className || classId}.${type}`);
    document.body.appendChild(link);
    link.click();
    link.parentNode?.removeChild(link);
    window.URL.revokeObjectURL(url);
  };

  const handleSubmit = async (e: React.SyntheticEvent) => {
    e.preventDefault();
    if (!selectedFile) return alert("Vui lòng chọn file!");

    setIsSubmitting(true);
    try {
      let resultBlob: Blob;
      if (uploadType === 'csv') {
        resultBlob = await authService.bulkRegisterCSV(selectedFile, classId);
        handleDownloadResult(resultBlob, 'csv');
      } else {
        resultBlob = await authService.bulkRegisterExcel(selectedFile, classId);
        handleDownloadResult(resultBlob, 'xlsx');
      }

      alert("Xử lý file hoàn tất! Vui lòng kiểm tra file kết quả vừa được tải xuống.");
      setSelectedFile(null);
      onClose();
    } catch (error: any) {
      console.error("Bulk register error:", error);
      alert("Lỗi: " + (error.response?.data?.error || "Vui lòng kiểm tra lại định dạng file"));
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-[70] flex items-center justify-center bg-black/50 backdrop-blur-sm p-4">
      <div className="bg-white rounded-2xl shadow-xl w-full max-w-md overflow-hidden animate-in fade-in zoom-in duration-200">
        <div className="flex items-center justify-between p-5 border-b">
          <h3 className="text-lg font-bold text-gray-800 flex items-center gap-2">
            <UserPlus size={20} className="text-indigo-600" /> Thêm học sinh vào lớp {className}
          </h3>
          <button onClick={onClose} disabled={isSubmitting} className="p-2 hover:bg-gray-100 rounded-full transition-colors">
            <X size={20} className="text-gray-400" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-6 space-y-6">
          <div className="flex p-1 bg-gray-100 rounded-xl">
            <button
              type="button"
              disabled={isSubmitting}
              onClick={() => { setUploadType('csv'); setSelectedFile(null); }}
              className={`flex-1 flex items-center justify-center gap-2 py-2 text-sm font-medium rounded-lg transition-all ${
                uploadType === 'csv' ? 'bg-white text-indigo-600 shadow-sm' : 'text-gray-500 hover:text-gray-700'
              }`}
            >
              <FileText size={16} /> CSV
            </button>
            <button
              type="button"
              disabled={isSubmitting}
              onClick={() => { setUploadType('excel'); setSelectedFile(null); }}
              className={`flex-1 flex items-center justify-center gap-2 py-2 text-sm font-medium rounded-lg transition-all ${
                uploadType === 'excel' ? 'bg-white text-green-600 shadow-sm' : 'text-gray-500 hover:text-gray-700'
              }`}
            >
              <FileSpreadsheet size={16} /> Excel
            </button>
          </div>

          <div 
            onClick={() => !isSubmitting && fileInputRef.current?.click()}
            className={`border-2 border-dashed rounded-2xl p-8 flex flex-col items-center justify-center transition-all group ${
                isSubmitting ? 'bg-gray-100 border-gray-200 cursor-not-allowed' : 'bg-gray-50 border-gray-200 hover:bg-indigo-50/50 hover:border-indigo-200 cursor-pointer'
            }`}
          >
            <input 
              type="file" 
              ref={fileInputRef} 
              hidden 
              accept={uploadType === 'csv' ? '.csv' : '.xlsx'} 
              onChange={handleFileChange}
            />
            <div className={`w-12 h-12 bg-white rounded-full flex items-center justify-center shadow-sm mb-3 ${!isSubmitting && 'group-hover:scale-110 transition-transform'}`}>
              {isSubmitting ? <Loader2 className="animate-spin text-indigo-500" size={24} /> : <Upload size={24} className={uploadType === 'csv' ? 'text-indigo-500' : 'text-green-500'} />}
            </div>
            {selectedFile ? (
              <p className="text-sm font-medium text-gray-800 break-all text-center">{selectedFile.name}</p>
            ) : (
              <div className="text-center">
                <p className="text-sm font-medium text-gray-700">Nhấn để tải file lên</p>
                <p className="text-xs text-gray-400 mt-1">Định dạng: {uploadType === 'csv' ? '.csv' : '.xlsx'}</p>
              </div>
            )}
          </div>

          <div className="flex gap-3">
            <button type="button" onClick={onClose} disabled={isSubmitting} className="flex-1 px-4 py-2.5 border border-gray-200 text-gray-600 rounded-xl font-semibold hover:bg-gray-50 transition-colors">
              Hủy
            </button>
            <button type="submit" disabled={!selectedFile || isSubmitting} className="flex-1 px-4 py-2.5 bg-indigo-600 text-white rounded-xl font-semibold hover:bg-indigo-700 transition-colors shadow-lg shadow-indigo-100 disabled:opacity-50">
              {isSubmitting ? "Đang xử lý..." : "Xác nhận thêm"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

/* =======================
    MAIN COMPONENT: STUDENT LIST
======================= */
interface StudentListProps {
  classId: number;
  className: string;
  onSelectStudent: (id: string, full_name: string) => void;
}

const StudentList: React.FC<StudentListProps> = ({ classId, className, onSelectStudent }) => {
  const [students, setStudents] = useState<Student[]>([]);
  const [total, setTotal] = useState(0);
  const [currentPage, setCurrentPage] = useState(1);
  const [isLoading, setIsLoading] = useState(false);
  const [isAddModalOpen, setIsAddModalOpen] = useState(false);
  const studentsPerPage = 10;

  const fetchStudents = useCallback(async () => {
    setIsLoading(true);
    try {
      const response = await academicService.getStudentsByClass(classId, currentPage, studentsPerPage);
      setStudents(response.data);
      setTotal(response.total);
    } catch (error) {
      console.error("Lỗi khi tải danh sách học sinh:", error);
    } finally {
      setIsLoading(false);
    }
  }, [classId, currentPage]);

  useEffect(() => {
    fetchStudents();
  }, [fetchStudents]);

  const totalPages = Math.ceil(total / studentsPerPage);

  return (
    <div className="space-y-4 relative">
      <div className="flex justify-end">
        <button 
          onClick={() => setIsAddModalOpen(true)}
          className="flex items-center gap-2 bg-indigo-600 text-white px-4 py-2 rounded-xl text-sm font-bold hover:bg-indigo-700 transition-all shadow-md active:scale-95"
        >
          <UserPlus size={18} />
          Thêm học sinh
        </button>
      </div>

      <div className="bg-white rounded-xl shadow-sm border border-gray-100 overflow-hidden relative min-h-[300px]">
        {isLoading && (
          <div className="absolute inset-0 bg-white/50 backdrop-blur-[1px] z-10 flex items-center justify-center">
            <Loader2 className="animate-spin text-indigo-600" size={32} />
          </div>
        )}

        <table className="w-full text-left text-sm">
          <thead className="bg-gray-50 text-gray-500 uppercase text-xs font-semibold">
            <tr>
              <th className="px-6 py-4">STT</th>
              <th className="px-6 py-4">Họ và Tên</th>
              <th className="px-6 py-4">Trạng thái</th>
              <th className="px-6 py-4 text-center">Thao tác</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {students.length > 0 ? (
              students.map((s) => (
                <tr key={s.id} className="hover:bg-indigo-50/30 transition">
                  <td className="px-6 py-4 font-medium text-indigo-600">{s.id}</td>
                  <td className="px-6 py-4 font-semibold text-gray-700">{s.full_name}</td>
                  <td className="px-6 py-4 text-gray-500 text-xs italic">Hoạt động</td>
                  <td className="px-6 py-4 text-center">
                    <button 
                      onClick={() => onSelectStudent(String(s.id), s.full_name)}
                      className="p-2 text-indigo-600 hover:bg-indigo-100 rounded-full transition"
                    >
                      <Eye size={18} />
                    </button>
                  </td>
                </tr>
              ))
            ) : !isLoading && (
              <tr>
                <td colSpan={4} className="px-6 py-20 text-center text-gray-400 italic">
                  Chưa có học sinh nào trong danh sách lớp {className}.
                </td>
              </tr>
            )}
          </tbody>
        </table>

        {total > 0 && (
          <div className="px-6 py-4 bg-gray-50 border-t flex justify-between items-center">
            <span className="text-xs text-gray-500">
              Trang {currentPage} / {totalPages} (Tổng {total} học sinh)
            </span>
            <div className="flex gap-2">
              <button 
                disabled={currentPage === 1 || isLoading}
                onClick={() => setCurrentPage(prev => prev - 1)}
                className="p-1 border rounded bg-white disabled:opacity-30 hover:bg-gray-50 transition"
              >
                <ChevronLeft size={20}/>
              </button>
              <button 
                disabled={currentPage === totalPages || isLoading}
                onClick={() => setCurrentPage(prev => prev + 1)}
                className="p-1 border rounded bg-white disabled:opacity-30 hover:bg-gray-50 transition"
              >
                <ChevronRight size={20}/>
              </button>
            </div>
          </div>
        )}
      </div>

      <AddStudentModal 
        isOpen={isAddModalOpen} 
        onClose={() => {
          setIsAddModalOpen(false);
          fetchStudents();
        }} 
        classId={classId}
        className={className}
      />
    </div>
  );
};

export default StudentList;