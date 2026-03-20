import React from 'react';
import { Settings, X } from 'lucide-react';

/* Định nghĩa kiểu dữ liệu cho Props */
interface AIConfigModalProps {
  isOpen: boolean;
  onClose: () => void;
  config: {
    detailLevel: number;
    promptFrequency: number;
    difficulty: number;
  };
  setConfig: React.Dispatch<React.SetStateAction<{
    detailLevel: number;
    promptFrequency: number;
    difficulty: number;
  }>>;
  onSave: () => void;
}

const AIConfigModal: React.FC<AIConfigModalProps> = ({ 
  isOpen, 
  onClose, 
  config, 
  setConfig, 
  onSave 
}) => {
  // Nếu không mở thì không render gì cả
  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm animate-in fade-in duration-200">
      <div className="bg-white rounded-2xl shadow-2xl w-full max-w-md overflow-hidden animate-in zoom-in-95 duration-200">
        
        {/* Header */}
        <div className="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
          <h3 className="font-bold text-gray-800 flex items-center gap-2">
            <Settings className="text-indigo-600" size={18} />
            Cấu hình Phản hồi AI
          </h3>
          <button 
            onClick={onClose} 
            className="text-gray-400 hover:text-gray-600 transition-colors"
          >
            <X size={20} />
          </button>
        </div>

        {/* Body */}
        <div className="p-6 space-y-6">
          {/* Mức độ chi tiết */}
          <div className="space-y-3">
            <div className="flex justify-between text-sm font-medium">
              <label className="text-gray-700">Mức độ chi tiết lời giải</label>
              <span className="text-indigo-600 font-bold">{config.detailLevel}%</span>
            </div>
            <input 
              type="range" 
              className="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer accent-indigo-600"
              value={config.detailLevel}
              onChange={(e) => setConfig((prev) => ({...prev, detailLevel: parseInt(e.target.value)}))}
            />
          </div>

          {/* Tần suất gợi mở */}
          <div className="space-y-3">
            <div className="flex justify-between text-sm font-medium">
              <label className="text-gray-700">Tần suất câu hỏi gợi mở</label>
              <span className="text-indigo-600 font-bold">{config.promptFrequency}%</span>
            </div>
            <input 
              type="range" 
              className="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer accent-indigo-600"
              value={config.promptFrequency}
              onChange={(e) => setConfig((prev) => ({...prev, promptFrequency: parseInt(e.target.value)}))}
            />
          </div>

          {/* Độ khó bài tập */}
          <div className="space-y-3">
            <div className="flex justify-between text-sm font-medium">
              <label className="text-gray-700">Độ khó bài tập tự động</label>
              <span className="text-indigo-600 font-bold">{config.difficulty}%</span>
            </div>
            <input 
              type="range" 
              className="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer accent-indigo-600"
              value={config.difficulty}
              onChange={(e) => setConfig((prev) => ({...prev, difficulty: parseInt(e.target.value)}))}
            />
          </div>
        </div>

        {/* Footer */}
        <div className="px-6 py-4 border-t border-gray-100 bg-gray-50 flex justify-end gap-3">
          <button 
            onClick={onClose} 
            className="px-4 py-2 text-sm font-medium text-gray-500 hover:text-gray-700 transition-colors"
          >
            Hủy bỏ
          </button>
          <button 
            onClick={onSave}
            className="bg-indigo-600 hover:bg-indigo-700 text-white px-6 py-2 rounded-lg text-sm font-bold shadow-md active:scale-95 transition-all"
          >
            Lưu cấu hình
          </button>
        </div>
      </div>
    </div>
  );
};

export default AIConfigModal;