import React, { useState, useEffect } from 'react';
import { ChevronRight, Folder, Loader2, Plus, X, UploadCloud } from 'lucide-react';
import { learningResourceService, type UploadDocumentRequest } from '../services/learning-rsc';
import { useAuth } from '../context/AuthContext';
import FileOverlay from '../components/Lesson/FileOverlay';
import { getFileIcon } from '../components/Lesson/FileIcon';

/* =======================
    Types
======================= */
type Grade = 6 | 7 | 8 | 9 | number;

export interface Lesson {
  id: number;
  title: string;
  grade_level: number;
  file_name: string;
  file_path: string;
  file_size: number;
  mime_type: string;
}

const Lessons: React.FC = () => {
  const { user } = useAuth();
  const isStudent = user?.role === 'student';
  const canUpload = user?.role === 'admin' || user?.role === 'teacher';

  const [viewingFile, setViewingFile] = useState<{
    url: string;
    title: string;
    contentType: string;
  } | null>(null);
  const [loadingFileId, setLoadingFileId] = useState<number | null>(null);

  const initialGrade = isStudent && user?.grade ? user.grade : 6;
  const [selectedGrade, setSelectedGrade] = useState<Grade>(initialGrade);

  const [lessons, setLessons] = useState<Lesson[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [pagination, setPagination] = useState({ page: 1, totalPages: 1 });

  const [isUploadModalOpen, setIsUploadModalOpen] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [uploadForm, setUploadForm] = useState<{
    file: File | null;
    title: string;
    grade_level: number;
    class_id?: number;
  }>({
    file: null,
    title: '',
    grade_level: 6,
  });

  const grades: Grade[] = [6, 7, 8, 9];

  const fetchLessons = async (grade: number, page: number) => {
    setLoading(true);
    try {
      const response = await learningResourceService.viewFileList({
        page: page,
        page_size: 10,
        grade_level: grade,
      });
      setLessons(response.items);
      setPagination({
        page: response.current_page,
        totalPages: response.total_pages
      });
    } catch (error) {
      console.error("Lỗi khi lấy danh sách bài học:", error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchLessons(selectedGrade, 1);
  }, [selectedGrade]);

  const handleOpenUpload = () => {
    setUploadForm({ file: null, title: '', grade_level: selectedGrade });
    setIsUploadModalOpen(true);
  };

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      setUploadForm(prev => ({
        ...prev,
        file: file,
        title: file.name.split('.').slice(0, -1).join('.')
      }));
    }
  };

  const handleSubmitUpload = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!uploadForm.file || !uploadForm.title) {
      alert("Vui lòng chọn file và nhập tiêu đề");
      return;
    }

    setUploading(true);
    try {
      await learningResourceService.upload({
        file: uploadForm.file,
        title: uploadForm.title,
        grade_level: uploadForm.grade_level,
        class_id: uploadForm.class_id
      } as UploadDocumentRequest);

      alert('Tải lên thành công!');
      setIsUploadModalOpen(false);
      fetchLessons(selectedGrade, 1);
    } catch (error) {
      alert('Có lỗi xảy ra khi tải file lên.');
    } finally {
      setUploading(false);
    }
  };

  const handleViewDetail = async (id: number, title: string) => {
    if (!id) return;
    setLoadingFileId(id);

    try {
      const { url, contentType } = await learningResourceService.viewFile(id);

      const cleanContentType = contentType.split(';')[0].trim().toLowerCase();

      setViewingFile({
        url: url,
        title: title,
        contentType: cleanContentType
      });
    } catch (error) {
      console.error("Lỗi khi xem file:", error);
      alert("Không thể tải tài liệu. Vui lòng thử lại.");
    } finally {
      setLoadingFileId(null);
    }
  };

  const closeViewer = () => {
    if (viewingFile) {
      URL.revokeObjectURL(viewingFile.url);
      setViewingFile(null);
    }
  };

  return (
    <div className="p-8 relative">
      {/* Header */}
      <div className="flex justify-between items-center mb-8">
        <h2 className="text-2xl font-bold text-gray-800">Thư viện bài giảng</h2>
        {canUpload && (
          <button
            onClick={handleOpenUpload}
            className="flex items-center gap-2 bg-indigo-600 hover:bg-indigo-700 text-white px-5 py-2.5 rounded-xl font-semibold transition-all shadow-md active:scale-95"
          >
            <Plus size={20} />
            Tải lên tài liệu
          </button>
        )}
      </div>

      <div className="flex gap-6 h-[calc(100vh-220px)]">
        {/* Sidebar */}
        {!isStudent && (
          <div className="w-1/4 bg-white rounded-2xl shadow-sm border border-gray-100 p-5">
            <h3 className="font-bold text-gray-500 uppercase text-xs tracking-wider mb-4 px-2">Phân loại khối lớp</h3>
            <div className="space-y-1">
              {grades.map((grade) => (
                <button
                  key={grade}
                  onClick={() => setSelectedGrade(grade)}
                  className={`w-full text-left px-4 py-3.5 rounded-xl flex items-center justify-between transition-all ${selectedGrade === grade ? 'bg-indigo-50 text-indigo-700 shadow-sm' : 'text-gray-600 hover:bg-gray-50'
                    }`}
                >
                  <span className="flex items-center gap-3 font-medium">
                    <Folder size={20} className={selectedGrade === grade ? 'text-indigo-500' : 'text-gray-400'} />
                    Khối lớp {grade}
                  </span>
                  {selectedGrade === grade && <ChevronRight size={18} />}
                </button>
              ))}
            </div>
          </div>
        )}

        {/* Main List */}
        <div className="flex-1 bg-white rounded-2xl shadow-sm border border-gray-100 p-6 flex flex-col overflow-hidden">
          <div className="flex justify-between items-center mb-6 border-b border-gray-50 pb-4">
            <h3 className="text-xl font-bold text-gray-800">Khối {selectedGrade}</h3>
            {loading && <Loader2 className="animate-spin text-indigo-500" size={20} />}
          </div>

          <div className="flex-1 overflow-y-auto pr-2 custom-scrollbar">
            {lessons.length > 0 ? (
              lessons.map((lesson) => {
                const fileName = lesson.file_name || "Unknown File";

                const fileInfo = getFileIcon(fileName);

                return (
                  <div key={lesson.id} className="p-4 border border-gray-100 rounded-xl mb-3 flex justify-between items-center bg-white hover:bg-gray-50 transition-colors group">
                    <div className="flex items-center gap-4">
                      <div className={`p-2 rounded-lg ${fileInfo.bgColor} ${fileInfo.color}`}>
                        {fileInfo.icon}
                      </div>

                      <div className="flex flex-col">
                        <span className="font-bold text-gray-800 group-hover:text-indigo-600 transition-colors">{lesson.title}</span>
                        <span className="text-[10px] text-gray-400 uppercase font-bold tracking-tight">{fileInfo.label}</span>
                      </div>

                    </div>
                    <button
                      onClick={() => handleViewDetail(lesson.id, lesson.title)}
                      disabled={loadingFileId === lesson.id}
                      className="text-xs font-bold text-indigo-600 border border-indigo-100 bg-white px-4 py-1.5 rounded-lg hover:bg-indigo-600 hover:text-white transition-all disabled:opacity-50"
                    >
                      {loadingFileId === lesson.id ? <Loader2 size={14} className="animate-spin" /> : 'Xem chi tiết'}
                    </button>
                  </div>
                );
              })
            ) : !loading && (
              <div className="text-center py-20 text-gray-400 italic">Chưa có tài liệu nào ở khối này.</div>
            )}
          </div>

          {/* Pagination */}
          {pagination.totalPages > 1 && (
            <div className="mt-6 pt-4 border-t flex justify-center gap-3">
              <button
                disabled={pagination.page === 1}
                onClick={() => fetchLessons(selectedGrade, pagination.page - 1)}
                className="px-4 py-2 text-sm border rounded-lg disabled:opacity-40"
              > Trước </button>
              <span className="flex items-center px-4 text-sm font-semibold">{pagination.page} / {pagination.totalPages}</span>
              <button
                disabled={pagination.page === pagination.totalPages}
                onClick={() => fetchLessons(selectedGrade, pagination.page + 1)}
                className="px-4 py-2 text-sm border rounded-lg disabled:opacity-40"
              > Sau </button>
            </div>
          )}
        </div>
      </div>

      {/* --- MODAL UPLOAD FORM --- */}
      {isUploadModalOpen && (
        <div className="fixed inset-0 z-[110] flex items-center justify-center p-4">
          <div className="absolute inset-0 bg-black/40 backdrop-blur-sm" onClick={() => !uploading && setIsUploadModalOpen(false)} />
          <div className="relative bg-white w-full max-w-md rounded-2xl shadow-2xl overflow-hidden animate-in fade-in zoom-in duration-200">
            <div className="flex items-center justify-between p-4 border-b">
              <h3 className="font-bold text-gray-800">Tải lên tài liệu mới</h3>
              <button onClick={() => setIsUploadModalOpen(false)} className="p-1 hover:bg-gray-100 rounded-full"><X size={20} /></button>
            </div>

            <form onSubmit={handleSubmitUpload} className="p-6 space-y-4">
              <div className="relative group">
                <input
                  type="file"
                  id="file-upload"
                  className="hidden"
                  accept=".doc,.docx,.pdf,.xls,.xlsx"
                  onChange={handleFileSelect}
                />
                <label
                  htmlFor="file-upload"
                  className={`flex flex-col items-center justify-center border-2 border-dashed rounded-xl p-6 cursor-pointer transition-all ${uploadForm.file ? 'border-green-400 bg-green-50' : 'border-gray-300 hover:border-indigo-400 hover:bg-indigo-50'
                    }`}
                >
                  {uploadForm.file ? (
                    <>
                      <div className={getFileIcon(uploadForm.file.name).color}>
                        {getFileIcon(uploadForm.file.name).icon}
                      </div>
                      <span className="text-sm font-medium text-gray-700 mt-2 line-clamp-1">{uploadForm.file.name}</span>
                    </>
                  ) : (
                    <>
                      <UploadCloud className="text-gray-400 group-hover:text-indigo-500 mb-2" size={32} />
                      <span className="text-sm text-gray-500">Nhấn để chọn file (.doc, .pdf, .xls)</span>
                    </>
                  )}
                </label>
              </div>

              <div>
                <label className="block text-xs font-bold text-gray-500 uppercase mb-1 ml-1">Tiêu đề hiển thị</label>
                <input
                  type="text"
                  required
                  value={uploadForm.title}
                  onChange={(e) => setUploadForm(prev => ({ ...prev, title: e.target.value }))}
                  placeholder="Ví dụ: Bài giảng số 1"
                  className="w-full px-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl outline-none"
                />
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-xs font-bold text-gray-500 uppercase mb-1 ml-1">Khối lớp</label>
                  <select
                    value={uploadForm.grade_level}
                    onChange={(e) => setUploadForm(prev => ({ ...prev, grade_level: Number(e.target.value) }))}
                    className="w-full px-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl outline-none"
                  >
                    {grades.map(g => <option key={g} value={g}>Lớp {g}</option>)}
                  </select>
                </div>
                <div>
                  <label className="block text-xs font-bold text-gray-500 uppercase mb-1 ml-1">ID Lớp (Tùy chọn)</label>
                  <input
                    type="number"
                    placeholder="Class ID"
                    onChange={(e) => setUploadForm(prev => ({ ...prev, class_id: e.target.value ? Number(e.target.value) : undefined }))}
                    className="w-full px-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl outline-none"
                  />
                </div>
              </div>

              <button
                type="submit"
                disabled={uploading || !uploadForm.file}
                className="w-full bg-indigo-600 text-white py-3 rounded-xl font-bold hover:bg-indigo-700 transition-all disabled:opacity-50 flex items-center justify-center gap-2"
              >
                {uploading ? <Loader2 className="animate-spin" size={20} /> : <Plus size={20} />}
                {uploading ? 'Đang tải lên...' : 'Xác nhận tải lên'}
              </button>
            </form>
          </div>
        </div>
      )}

      {viewingFile && (
        <FileOverlay
          url={viewingFile.url}
          title={viewingFile.title}
          contentType={viewingFile.contentType}
          onClose={closeViewer}
        />
      )}
    </div>
  );
};

export default Lessons;