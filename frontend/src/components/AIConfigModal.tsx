import React, { useEffect, useState } from 'react';
import { Settings, X, GraduationCap, BrainCircuit, LineChart } from 'lucide-react';
import { aiTaskService } from '../services/aiTaskService';

/* =======================
    Constants & Mapping
======================= */
const LEVELS = [1, 2, 3, 4, 5];

const CONFIG_LABELS = {
  detailLevel: [
    { label: 'Sơ lược', color: 'text-gray-400' },
    { label: 'Cơ bản', color: 'text-blue-400' },
    { label: 'Đầy đủ', color: 'text-green-500' },
    { label: 'Chuyên sâu', color: 'text-orange-500' },
    { label: 'Học thuật', color: 'text-red-600' }
  ],
  promptFrequency: [
    { label: 'Thụ động', color: 'text-gray-400' },
    { label: 'Nhắc nhở', color: 'text-blue-400' },
    { label: 'Tương tác', color: 'text-indigo-500' },
    { label: 'Khơi gợi', color: 'text-purple-500' },
    { label: 'Socrates', color: 'text-pink-600' }
  ],
  difficulty: [
    { label: 'Làm quen', color: 'text-emerald-400' },
    { label: 'Cơ bản', color: 'text-blue-500' },
    { label: 'Thử thách', color: 'text-amber-500' },
    { label: 'Nâng cao', color: 'text-orange-600' },
    { label: 'Olympic', color: 'text-red-700' }
  ]
};

/* =======================
    Types
======================= */
interface AIConfigModalProps {
  isOpen: boolean;
  onClose: () => void;
  classId?: number;
  userRole: 'teacher' | 'student' | 'admin';
  onRefresh?: () => void;
}

/* =======================
    Main Component
======================= */
const AIConfigModal: React.FC<AIConfigModalProps> = ({ 
  isOpen, 
  onClose, 
  classId,
  userRole,
  onRefresh 
}) => {
  // State nội bộ để quản lý việc kéo thả trên UI
  const [localConfig, setLocalConfig] = useState({
    detailLevel: 3,
    promptFrequency: 3,
    difficulty: 3
  });
  const [loading, setLoading] = useState(false);

  // 1. Fetch dữ liệu khi mở Modal
  useEffect(() => {
    if (isOpen) {
      loadCurrentConfig();
    }
  }, [isOpen, classId]);

  const loadCurrentConfig = async () => {
    setLoading(true);
    try {
      const config = await aiTaskService.getAIConfig(classId);
      setLocalConfig({
        detailLevel: config.detail_level,
        promptFrequency: config.prompt_frequency,
        difficulty: config.difficulty_level
      });
    } catch (err) {
      console.error("Failed to fetch AI Config");
    } finally {
      setLoading(false);
    }
  };

  // 2. Xử lý lưu dữ liệu
  const handleSave = async () => {
    if (!classId) return;
    setLoading(true);
    try {
      if (userRole === 'teacher' || userRole === 'admin') {
        // Nếu là giảng viên: Cập nhật cấu hình lớp
        await aiTaskService.updateClassConfig({
          class_id: classId,
          detail_level: localConfig.detailLevel,
          prompt_frequency: localConfig.promptFrequency,
          difficulty_level: localConfig.difficulty
        });
      } else {
        // // Nếu là học sinh: Cập nhật cấu hình cá nhân
        // await aiTaskService.updateStudentConfig({
        //   class_id: classId,
        //   detail_level: localConfig.detailLevel,
        //   prompt_frequency: localConfig.promptFrequency,
        //   difficulty_level: localConfig.difficulty
        // });
      }
      
      if (onRefresh) onRefresh();
      onClose();
    } catch (error) {
      alert("Lỗi khi lưu cấu hình. Vui lòng thử lại.");
    } finally {
      setLoading(false);
    }
  };

  if (!isOpen) return null;

  const renderSlider = (
    key: keyof typeof localConfig, 
    title: string, 
    icon: React.ReactNode
  ) => {
    const currentLevel = localConfig[key];
    const labelsKey = key === 'difficulty' ? 'difficulty' : key;
    const info = CONFIG_LABELS[labelsKey][currentLevel - 1] || { label: 'Unknown', color: 'text-gray-400' };

    return (
      <div className="space-y-4">
        <div className="flex justify-between items-end">
          <label className="text-sm font-bold text-gray-700 flex items-center gap-2">
            {icon} {title}
          </label>
          <span className={`text-xs font-black uppercase tracking-widest ${info.color}`}>
             Bậc {currentLevel}: {info.label}
          </span>
        </div>
        
        <div className="relative pt-1">
          <input 
            type="range" 
            min="1" 
            max="5" 
            step="1"
            disabled={loading}
            className="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer accent-indigo-600 disabled:opacity-50"
            value={localConfig[key]}
            onChange={(e) => setLocalConfig(prev => ({...prev, [key]: parseInt(e.target.value)}))}
          />
          <div className="flex justify-between px-1 mt-2">
            {LEVELS.map((lvl) => (
              <span key={lvl} className={`text-[10px] font-bold ${localConfig[key] === lvl ? 'text-indigo-600' : 'text-gray-300'}`}>
                L{lvl}
              </span>
            ))}
          </div>
        </div>
      </div>
    );
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm animate-in fade-in duration-200">
      <div className="bg-white rounded-3xl shadow-2xl w-full max-w-md overflow-hidden border border-gray-100 animate-in zoom-in-95 duration-200">
        
        {/* Header */}
        <div className="px-8 py-6 border-b border-gray-50 flex justify-between items-center bg-white">
          <div className="flex items-center gap-3">
            <div className="p-2 bg-indigo-50 rounded-xl text-indigo-600">
              <Settings size={22} />
            </div>
            <div>
              <h3 className="font-black text-gray-800 leading-none">
                {userRole === 'teacher' ? 'Thiết lập Lớp học' : 'Cấu hình Trợ lý'}
              </h3>
              <p className="text-[11px] text-gray-400 mt-1 uppercase tracking-tighter font-bold">
                {userRole === 'teacher' ? 'Điều chỉnh phương pháp cho cả lớp' : 'Tùy chỉnh phong cách học của bạn'}
              </p>
            </div>
          </div>
          <button onClick={onClose} className="text-gray-300 hover:text-gray-500 transition-colors p-1">
            <X size={24} />
          </button>
        </div>

        {/* Body */}
        <div className="p-8 space-y-10">
          {loading && <div className="text-center text-xs text-indigo-500 font-bold animate-pulse">Đang tải dữ liệu cấu hình...</div>}
          
          {renderSlider('detailLevel', 'Độ sâu lời giải', <GraduationCap size={18} className="text-blue-500" />)}
          {renderSlider('promptFrequency', 'Tư duy gợi mở', <BrainCircuit size={18} className="text-purple-500" />)}
          {renderSlider('difficulty', 'Độ khó bài tập', <LineChart size={18} className="text-orange-500" />)}
        </div>

        {/* Footer */}
        <div className="px-8 py-6 bg-gray-50/50 flex flex-col gap-3">
          <button 
            onClick={handleSave}
            disabled={loading}
            className="w-full bg-indigo-600 hover:bg-indigo-700 disabled:bg-indigo-300 text-white py-4 rounded-2xl text-sm font-black shadow-lg shadow-indigo-200 active:scale-[0.98] transition-all uppercase tracking-widest"
          >
            {loading ? 'Đang xử lý...' : 'Lưu thay đổi'}
          </button>
          <button 
            onClick={onClose} 
            disabled={loading}
            className="w-full py-2 text-xs font-bold text-gray-400 hover:text-gray-600 transition-colors"
          >
            Hủy bỏ
          </button>
        </div>
      </div>
    </div>
  );
};

export default AIConfigModal;