import React, { useState } from 'react';
import { X, Calendar, Target } from 'lucide-react';
import { academicService } from '../../services/academic';
import { toast } from 'react-hot-toast';

interface Props {
  isOpen: boolean;
  onClose: () => void;
  onSuccess: () => void;
}

const CreateSemesterModal: React.FC<Props> = ({ isOpen, onClose, onSuccess }) => {
  const [loading, setLoading] = useState(false);
  const [formData, setFormData] = useState({
    academic_year: `${new Date().getFullYear()}-${new Date().getFullYear() + 1}`,
    term: 1,
  });

  if (!isOpen) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    try {
      await academicService.createSemester({
        academic_year: formData.academic_year,
        term: formData.term,
        is_active: true,
        // Backend auto handle start_date and end_date based on academic_year and term, so we can send dummy dates here
        start_date: new Date().toISOString(),
        end_date: new Date().toISOString(),
      });
      toast.success("Kích hoạt học kỳ mới thành công!");
      onSuccess();
      onClose();
    } catch (error) {
      toast.error("Không thể tạo học kỳ. Vui lòng thử lại.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-[200] flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm animate-in fade-in duration-200">
      <div className="bg-white rounded-2xl shadow-2xl w-full max-w-md overflow-hidden animate-in zoom-in-95 duration-200">
        <div className="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-indigo-50/50">
          <h3 className="text-lg font-bold text-gray-900 flex items-center gap-2">
            <Calendar className="text-indigo-600" size={20} />
            Tạo Học Kỳ Mới
          </h3>
          <button onClick={onClose} className="p-1 hover:bg-gray-200 rounded-full transition-colors">
            <X size={20} className="text-gray-500" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-6 space-y-4">
          <div>
            <label className="block text-sm font-semibold text-gray-700 mb-1">Năm học</label>
            <input
              type="text"
              placeholder="VD: 2025-2026"
              className="w-full px-4 py-2 border border-gray-300 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500 outline-none transition-all"
              value={formData.academic_year}
              onChange={(e) => setFormData({ ...formData, academic_year: e.target.value })}
              required
            />
          </div>

          <div>
            <label className="block text-sm font-semibold text-gray-700 mb-1">Học kỳ</label>
            <div className="grid grid-cols-2 gap-3">
              {[1, 2].map((t) => (
                <button
                  key={t}
                  type="button"
                  onClick={() => setFormData({ ...formData, term: t })}
                  className={`py-2 rounded-xl border-2 font-medium transition-all ${
                    formData.term === t 
                    ? 'border-indigo-600 bg-indigo-50 text-indigo-600' 
                    : 'border-gray-100 bg-gray-50 text-gray-500 hover:border-gray-200'
                  }`}
                >
                  Học kỳ {t}
                </button>
              ))}
            </div>
          </div>

          <div className="p-3 bg-amber-50 rounded-xl border border-amber-100 flex gap-3">
            <Target className="text-amber-600 shrink-0" size={18} />
            <p className="text-xs text-amber-800">
              <b>Lưu ý:</b> Khi tạo học kỳ mới, tất cả học kỳ cũ sẽ tự động được chuyển sang trạng thái <b>Ngưng hoạt động</b>.
            </p>
          </div>

          <div className="flex gap-3 pt-2">
            <button
              type="button"
              onClick={onClose}
              className="flex-1 px-4 py-2.5 border border-gray-300 text-gray-700 font-semibold rounded-xl hover:bg-gray-50 transition-colors"
            >
              Hủy
            </button>
            <button
              type="submit"
              disabled={loading}
              className="flex-1 px-4 py-2.5 bg-indigo-600 text-white font-semibold rounded-xl hover:bg-indigo-700 disabled:opacity-50 transition-all shadow-lg shadow-indigo-200"
            >
              {loading ? "Đang xử lý..." : "Kích hoạt ngay"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default CreateSemesterModal;