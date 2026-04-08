import React, { useEffect, useState, useCallback } from 'react';
import { AlertCircle, Activity, Loader2 } from 'lucide-react';
import reportService from '../../services/report';
/* =======================
    Types
======================= */
interface HardestTopic {
  topic_id: number;
  topic_name: string;
  grade_level: number;
  total_user: number;
  total_mistake: number;
  top_mistake: string;
}

interface DifficultTopicsCardProps {
  mode: 'global' | 'class' | 'grade';
  filterId?: number | string;
  title?: string;
}

/* =======================
    Component
======================= */
const DifficultTopicsCard: React.FC<DifficultTopicsCardProps> = ({ 
  mode, 
  filterId, 
  title = "Chủ đề gây khó khăn nhất" 
}) => {
  const [topics, setTopics] = useState<HardestTopic[]>([]);
  const [loading, setLoading] = useState(true);

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      let response;
      if (mode === 'class' && filterId) {
        response = await reportService.getHardestTopicsByClass(filterId);
      } else if (mode === 'grade' && filterId) {
        response = await reportService.getHardestTopicsByGrade(filterId);
      } else {
        response = await reportService.getHardestTopicsGlobal();
      }
      
      setTopics(response.data || []);
    } catch (error) {
      console.error("Error fetching hardest topics:", error);
    } finally {
      setLoading(false);
    }
  }, [mode, filterId]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  return (
    <div className="bg-white rounded-xl shadow-sm border border-gray-100 p-6 flex flex-col h-full min-h-[350px]">
      <div className="flex items-center justify-between mb-6">
        <div className="flex items-center gap-2">
          <AlertCircle className="text-orange-500" size={20} />
          <h3 className="font-bold text-gray-800">{title}</h3>
        </div>
        {loading && <Loader2 size={18} className="animate-spin text-gray-400" />}
      </div>

      <div className="space-y-4 overflow-y-auto max-h-[500px] pr-2">
        {!loading && topics.length === 0 && (
          <div className="text-center py-10 text-gray-400 text-sm">
            Không có dữ liệu thống kê
          </div>
        )}

        {topics.map((item) => (
          <div 
            key={item.topic_id} 
            className="flex items-center justify-between p-4 bg-orange-50 rounded-xl border border-orange-100 hover:bg-orange-100 transition-all group"
          >
            <div className="flex-1">
              <div className="flex items-center gap-2">
                <h4 className="font-bold text-sm text-gray-800 group-hover:text-orange-900 transition-colors">
                  {item.topic_name}
                </h4>
                <span className="text-[10px] bg-white text-orange-600 px-1.5 py-0.5 rounded border border-orange-200 font-bold">
                  Khối {item.grade_level}
                </span>
              </div>
              <p className="text-xs text-orange-700 mt-1 italic">
                Lỗi phổ biến: <span className="font-semibold">{item.top_mistake || "Chưa xác định"}</span>
              </p>
            </div>

            <div className="flex flex-col items-end gap-1 ml-4">
              <div className="flex items-center gap-1.5 text-xs font-bold text-orange-800 bg-white px-3 py-1.5 rounded-lg border border-orange-200 shadow-sm">
                <Activity size={14} className="text-orange-500" />
                {item.total_mistake} lượt
              </div>
              <p className="text-[10px] text-orange-600 font-medium">
                {item.total_user} học sinh
              </p>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default DifficultTopicsCard;